package coreconfig

import (
	"os"
	"path/filepath"
	"strings"
)

// xrayPrivateCIDRs 是 xray 内置 geoip:private 的常用等价网段。
//
// xray 解析 geoip:private 需要 geoip.dat；文件缺失时整份配置拒载
// （failed to open geoip.dat > illegal ip rule: geoip:private）。这里用显式
// CIDR 代替，既保留"私有/保留地址直连"的语义，又不再依赖 geo 文件。
var xrayPrivateCIDRs = []interface{}{
	"10.0.0.0/8",
	"172.16.0.0/12",
	"192.168.0.0/16",
	"127.0.0.0/8",
	"169.254.0.0/16",
	"100.64.0.0/10",
	"198.18.0.0/15",
	"192.0.2.0/24",
	"198.51.100.0/24",
	"203.0.113.0/24",
	"224.0.0.0/4",
	"240.0.0.0/4",
	"::1/128",
	"fc00::/7",
	"fe80::/10",
	"ff00::/8",
}

// DropMissingXrayGeoData 在 geoip.dat / geosite.dat 不存在时，处理 xray
// routing 规则里对内置数据集的引用：
//   - geoip:private 展开成显式私有 CIDR，保留内网直连语义；
//   - 其它 geoip:* / geosite:* 从规则中移除（没有文件无法解析）；
//   - 移除后不再有任何匹配条件的规则整条删除，避免匹配全部流量。
//
// 背景与 sing-box 的 DropMissingSingboxLocalRuleSets 相同：规则文件是异步
// 下载/推送的，首次安装或断网时可能还没到位。宁可暂时少一条分流规则，也不
// 能让核心因为一个 geo 文件起不来；文件补齐后的下一次同步会自动恢复（规则
// 仍在 DB / core_configs 里）。
//
// 返回被调整或删除的规则数量。
func DropMissingXrayGeoData(fullConfig map[string]interface{}, rulesDir string) int {
	if fullConfig == nil || rulesDir == "" {
		return 0
	}
	routing, ok := fullConfig["routing"].(map[string]interface{})
	if !ok || routing == nil {
		return 0
	}
	rules, ok := routing["rules"].([]interface{})
	if !ok || len(rules) == 0 {
		return 0
	}

	hasGeoIP := fileNonEmpty(filepath.Join(rulesDir, "geoip.dat"))
	hasGeoSite := fileNonEmpty(filepath.Join(rulesDir, "geosite.dat"))
	if hasGeoIP && hasGeoSite {
		return 0
	}

	changed := 0
	out := make([]interface{}, 0, len(rules))
	for _, item := range rules {
		rule, ok := item.(map[string]interface{})
		if !ok || rule == nil {
			out = append(out, item)
			continue
		}

		touched := false
		if !hasGeoIP {
			if ips, ok := rule["ip"].([]interface{}); ok {
				newIPs := make([]interface{}, 0, len(ips)+len(xrayPrivateCIDRs))
				privateExpanded := false
				for _, v := range ips {
					s, _ := v.(string)
					switch {
					case strings.EqualFold(strings.TrimSpace(s), "geoip:private"):
						if !privateExpanded {
							newIPs = append(newIPs, xrayPrivateCIDRs...)
							privateExpanded = true
						}
						touched = true
					case strings.HasPrefix(strings.ToLower(strings.TrimSpace(s)), "geoip:"):
						touched = true
					default:
						newIPs = append(newIPs, v)
					}
				}
				if touched {
					if len(newIPs) == 0 {
						delete(rule, "ip")
					} else {
						rule["ip"] = newIPs
					}
				}
			}
		}

		if !hasGeoSite {
			if domains, ok := rule["domain"].([]interface{}); ok {
				newDomains := make([]interface{}, 0, len(domains))
				removed := false
				for _, v := range domains {
					s, _ := v.(string)
					if strings.HasPrefix(strings.ToLower(strings.TrimSpace(s)), "geosite:") {
						removed = true
						continue
					}
					newDomains = append(newDomains, v)
				}
				if removed {
					touched = true
					if len(newDomains) == 0 {
						delete(rule, "domain")
					} else {
						rule["domain"] = newDomains
					}
				}
			}
		}

		if !touched {
			out = append(out, rule)
			continue
		}
		changed++
		if hasRuleMatchCondition(rule) {
			out = append(out, rule)
		}
	}
	routing["rules"] = out
	return changed
}

// hasRuleMatchCondition 判断规则在摘掉 domain/ip 后是否还有任何匹配条件。
// 只有 type/ruleTag/outboundTag/balancerTag 的规则会匹配所有流量，必须删除。
func hasRuleMatchCondition(rule map[string]interface{}) bool {
	for _, key := range []string{
		"domain", "ip", "port", "network", "source", "user",
		"inboundTag", "protocol", "attrs", "domainMatcher",
	} {
		if v, exists := rule[key]; exists && v != nil {
			return true
		}
	}
	return false
}

func fileNonEmpty(path string) bool {
	fi, err := os.Stat(path)
	return err == nil && fi.Size() > 0
}
