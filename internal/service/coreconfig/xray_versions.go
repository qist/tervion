package coreconfig

// Xray 26.12.22 / 26.12.31 版本间的配置字段变化（面板存储形状保持最新写法，
// 输出运行配置时按目标核心版本双向归一）：
//
//   - 26.12.22（#7505 同批）：
//     * proxy 出站嵌套 → 扁平 / mux → multiplex（见 flat_outbounds.go）
//     * blackhole 出站弃用 → freedom + firewall block（见 flat_outbounds.go）
//     * freedom finalRules 更名为 firewall；规则新增 reply、blockDelay 弃用改 delay
//     * finalmask 新增 UDP turn
//   - 26.12.31（#7531 / #7790 / #7811）：
//     * finalmask sudoku 移除，改为 tsudoku（password 必须是 UUID，字段为
//       paddingRate / lowEntropy）
//     * XDRIVE 统一 endpoint（旧 remoteFolder 为别名）；S3 改为 bucket URL
//       endpoint + s3.prefix；新增 service=db（MySQL/PostgreSQL/Redis）+ db 配置
//     * routing 规则新增 userLevel（PortList，如 "1,3-5"）
//
// 9.0 版面板若把新字段直接下发给旧核心会启动失败（xray 对部分段严格校验），
// 因此旧核心时降级/剥离，新核心时把存量旧写法升级为最新写法。

import (
	"crypto/md5"
	"encoding/hex"
	"net/url"
	"strings"
)

var (
	xray2631MinVersion = [3]int{26, 12, 31}
	xrayFirewallMinVer = [3]int{26, 12, 22}
)

// NormalizeXrayVersionedFeatures 按目标核心版本归一 26.12.x 新增/改名的配置字段。
// 在 NormalizeXrayOutbounds 之后调用，统一处理 inbounds/outbounds/streamSettings/routing。
func NormalizeXrayVersionedFeatures(fullConfig map[string]interface{}, coreVersion string) {
	if fullConfig == nil {
		return
	}
	newFirewall := coreVersionAtLeast(coreVersion, xrayFirewallMinVer)
	new2631 := coreVersionAtLeast(coreVersion, xray2631MinVersion)

	for _, section := range []string{"inbounds", "outbounds"} {
		items, ok := fullConfig[section].([]interface{})
		if !ok {
			continue
		}
		for _, raw := range items {
			item, ok := raw.(map[string]interface{})
			if !ok {
				continue
			}
			if ss, ok := item["streamSettings"].(map[string]interface{}); ok {
				normalizeXrayStreamSettings(ss, newFirewall, new2631)
			}
			if section == "outbounds" {
				if proto, _ := item["protocol"].(string); strings.EqualFold(strings.TrimSpace(proto), "freedom") {
					if settings, ok := item["settings"].(map[string]interface{}); ok {
						normalizeXrayFreedomSettings(settings, newFirewall)
					}
				}
			}
		}
	}

	normalizeXrayRoutingRules(fullConfig, new2631)
}

func normalizeXrayStreamSettings(ss map[string]interface{}, newFirewall, new2631 bool) {
	if fm, ok := ss["finalmask"].(map[string]interface{}); ok {
		normalizeXrayFinalmask(fm, newFirewall, new2631)
	}
	if xs, ok := ss["xdriveSettings"].(map[string]interface{}); ok {
		normalizeXrayXDriveSettings(xs, new2631)
	}
}

// ── finalmask: sudoku ↔ tsudoku / turn ────────────────────────────────────────

func normalizeXrayFinalmask(fm map[string]interface{}, newFirewall, new2631 bool) {
	for _, proto := range []string{"tcp", "udp"} {
		entries, ok := fm[proto].([]interface{})
		if !ok {
			continue
		}
		out := make([]interface{}, 0, len(entries))
		for _, raw := range entries {
			entry, ok := raw.(map[string]interface{})
			if !ok {
				out = append(out, raw)
				continue
			}
			typ, _ := entry["type"].(string)
			settings, _ := entry["settings"].(map[string]interface{})
			switch strings.ToLower(strings.TrimSpace(typ)) {
			case "sudoku":
				if new2631 {
					entry["type"] = "tsudoku"
					entry["settings"] = normalizeTsudokuSettings(sudokuToTsudoku(settings))
				}
			case "tsudoku":
				if !new2631 {
					entry["type"] = "sudoku"
					entry["settings"] = tsudokuToSudoku(settings)
				} else {
					entry["settings"] = normalizeTsudokuSettings(settings)
				}
			case "turn":
				// TURN 是 26.12.22 新增的 UDP mask；更旧的核心不认识会拒载。
				if !newFirewall || proto != "udp" {
					continue
				}
			}
			out = append(out, entry)
		}
		fm[proto] = out
	}
}

var xrayUUIDRe = func(s string) bool {
	if len(s) != 36 {
		return false
	}
	for i, c := range s {
		switch i {
		case 8, 13, 18, 23:
			if c != '-' {
				return false
			}
		default:
			if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')) {
				return false
			}
		}
	}
	return true
}

// legacySudokuPasswordToUUID 把旧 sudoku 的任意字符串密码确定性映射为 UUID。
// 新旧算法不同，无法保持原密码加密语义；但双方（服务端/客户端）由同一旧配置
// 推导出同一 UUID，至少保证升级后仍能连通。
func legacySudokuPasswordToUUID(p string) string {
	p = strings.TrimSpace(p)
	if xrayUUIDRe(p) {
		return strings.ToLower(p)
	}
	sum := md5.Sum([]byte(p))
	h := hex.EncodeToString(sum[:])
	return h[0:8] + "-" + h[8:12] + "-" + h[12:16] + "-" + h[16:20] + "-" + h[20:32]
}

func sudokuToTsudoku(settings map[string]interface{}) map[string]interface{} {
	out := map[string]interface{}{}
	if settings == nil {
		settings = map[string]interface{}{}
	}
	password, _ := settings["password"].(string)
	out["password"] = legacySudokuPasswordToUUID(password)
	// 新核心只有 paddingRate（0..1），旧字段是 paddingMin/Max（字节数）。
	// 取旧中值 / 64 作近似；旧默认 2..7 → 约 0.07。
	if rate, ok := asFloat(settings["paddingRate"]); ok {
		out["paddingRate"] = clampRate(rate)
	} else {
		minV, _ := asFloat(settings["paddingMin"])
		maxV, _ := asFloat(settings["paddingMax"])
		if minV == 0 && maxV == 0 {
			minV, _ = asFloat(settings["padding_min"])
			maxV, _ = asFloat(settings["padding_max"])
		}
		if minV > 0 || maxV > 0 {
			out["paddingRate"] = clampRate((minV + maxV) / 2 / 64)
		}
	}
	if low, ok := settings["lowEntropy"].(bool); ok {
		out["lowEntropy"] = low
	} else if ascii, _ := settings["ascii"].(string); strings.Contains(strings.ToLower(ascii), "entropy") {
		out["lowEntropy"] = true
	}
	return out
}

func tsudokuToSudoku(settings map[string]interface{}) map[string]interface{} {
	out := map[string]interface{}{}
	if settings == nil {
		settings = map[string]interface{}{}
	}
	password, _ := settings["password"].(string)
	out["password"] = password
	low, _ := settings["lowEntropy"].(bool)
	if low {
		out["ascii"] = "prefer_entropy"
	} else {
		out["ascii"] = "prefer_ascii"
	}
	// paddingRate（0..1）折算回旧 paddingMin/Max 字节数（与升级映射互逆）
	rate, _ := asFloat(settings["paddingRate"])
	if rate > 0 {
		v := uint32(rate * 64)
		if v < 1 {
			v = 1
		}
		out["paddingMin"] = v
		out["paddingMax"] = v
	}
	out["customTable"] = "xxppvvvv"
	return out
}

func clampRate(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

// normalizeTsudokuSettings 保证 tsudoku 输出满足 xray 校验：password 必须是 UUID，
// paddingRate 在 0..1。非 UUID 密码按与旧 sudoku 相同的确定性规则映射。
func normalizeTsudokuSettings(settings map[string]interface{}) map[string]interface{} {
	out := map[string]interface{}{}
	for k, v := range settings {
		out[k] = v
	}
	password, _ := out["password"].(string)
	out["password"] = legacySudokuPasswordToUUID(password)
	if rate, ok := asFloat(out["paddingRate"]); ok {
		out["paddingRate"] = clampRate(rate)
	} else {
		delete(out, "paddingRate")
	}
	return out
}

func asFloat(v interface{}) (float64, bool) {
	switch n := v.(type) {
	case float64:
		return n, true
	case float32:
		return float64(n), true
	case int:
		return float64(n), true
	case int64:
		return float64(n), true
	case uint64:
		return float64(n), true
	default:
		return 0, false
	}
}

// ── freedom: finalRules → firewall → finalRules ─────────────────────────────

func normalizeXrayFreedomSettings(settings map[string]interface{}, newFirewall bool) {
	if settings == nil {
		return
	}
	rulesRaw, hasFirewall := settings["firewall"]
	oldRaw, hasFinalRules := settings["finalRules"]

	if newFirewall {
		if !hasFirewall && hasFinalRules {
			settings["firewall"] = oldRaw
			rulesRaw = oldRaw
		}
		delete(settings, "finalRules")
		normalizeXrayFirewallRules(rulesRaw, true)
		return
	}

	// 旧核心：只认 finalRules；删除新字段及 reply，blockDelay→delay。
	if hasFirewall && !hasFinalRules {
		settings["finalRules"] = rulesRaw
		oldRaw = rulesRaw
	}
	delete(settings, "firewall")
	normalizeXrayFirewallRules(oldRaw, false)
}

func normalizeXrayFirewallRules(raw interface{}, newCore bool) {
	rules, ok := raw.([]interface{})
	if !ok {
		return
	}
	for _, r := range rules {
		rule, ok := r.(map[string]interface{})
		if !ok {
			continue
		}
		if bd, has := rule["blockDelay"]; has {
			if _, hasDelay := rule["delay"]; !hasDelay {
				rule["delay"] = bd
			}
			delete(rule, "blockDelay")
		}
		if !newCore {
			delete(rule, "reply")
		}
	}
}

// ── XDRIVE: remoteFolder/s3 旧字段 ↔ endpoint/s3.prefix/db ──────────────────

func normalizeXrayXDriveSettings(xs map[string]interface{}, new2631 bool) {
	if xs == nil {
		return
	}
	service, _ := xs["service"].(string)
	service = strings.ToLower(strings.TrimSpace(service))
	if new2631 {
		normalizeXDriveToNew(xs, service)
		return
	}
	normalizeXDriveToOld(xs, service)
}

func normalizeXDriveToNew(xs map[string]interface{}, service string) {
	endpoint, _ := xs["endpoint"].(string)
	remoteFolder, _ := xs["remoteFolder"].(string)
	if endpoint == "" {
		if service == "s3" {
			// 旧 S3 配置：remoteFolder 是对象前缀；endpoint/bucket/pathStyle 在 s3 对象里。
			endpoint = legacyS3BucketURL(xs)
		}
		if endpoint == "" {
			endpoint = remoteFolder
		}
	}
	if endpoint != "" {
		xs["endpoint"] = endpoint
	}
	delete(xs, "remoteFolder")

	switch service {
	case "s3":
		s3, _ := xs["s3"].(map[string]interface{})
		if s3 != nil {
			if _, has := s3["prefix"]; !has && remoteFolder != "" {
				s3["prefix"] = remoteFolder
			}
			delete(s3, "endpoint")
			delete(s3, "bucket")
			delete(s3, "pathStyle")
		}
	}
}

// legacyS3BucketURL 把旧 S3 字段（s3.endpoint + s3.bucket + s3.pathStyle）拼成
// 新核要求的完整 bucket URL；已经填了 endpoint/remoteFolder 的按原值。
func legacyS3BucketURL(xs map[string]interface{}) string {
	s3, _ := xs["s3"].(map[string]interface{})
	if s3 == nil {
		return ""
	}
	base, _ := s3["endpoint"].(string)
	bucket, _ := s3["bucket"].(string)
	if base == "" {
		return ""
	}
	pathStyle := true
	if b, ok := s3["pathStyle"].(bool); ok {
		pathStyle = b
	}
	u, err := url.Parse(strings.TrimSpace(base))
	if err != nil || u.Scheme == "" || u.Host == "" {
		return base
	}
	if bucket == "" {
		return strings.TrimRight(base, "/")
	}
	if pathStyle {
		u.Path = strings.TrimRight(u.Path, "/") + "/" + bucket
		return u.String()
	}
	u.Host = bucket + "." + u.Host
	return u.String()
}

func normalizeXDriveToOld(xs map[string]interface{}, service string) {
	endpoint, _ := xs["endpoint"].(string)
	if service == "s3" {
		s3, _ := xs["s3"].(map[string]interface{})
		if endpoint != "" {
			oldEndpoint, bucket, pathStyle := splitNewS3Endpoint(endpoint)
			if oldEndpoint != "" {
				if s3 == nil {
					s3 = map[string]interface{}{}
					xs["s3"] = s3
				}
				if s3["endpoint"] == nil {
					s3["endpoint"] = oldEndpoint
				}
				if s3["bucket"] == nil && bucket != "" {
					s3["bucket"] = bucket
				}
				if s3["pathStyle"] == nil {
					s3["pathStyle"] = pathStyle
				}
			}
		}
		if s3 != nil {
			if prefix, ok := s3["prefix"].(string); ok && prefix != "" {
				if _, has := xs["remoteFolder"]; !has {
					xs["remoteFolder"] = prefix
				}
				delete(s3, "prefix")
			}
		}
		delete(xs, "endpoint")
		delete(xs, "db")
		return
	}
	if endpoint != "" {
		if _, has := xs["remoteFolder"]; !has {
			xs["remoteFolder"] = endpoint
		}
	}
	delete(xs, "endpoint")
	delete(xs, "db")
}

// splitNewS3Endpoint 把新式 bucket URL 拆回旧式 endpoint/bucket/pathStyle。
// 有路径 → path-style；无路径（virtual-hosted）把首段主机名当 bucket。
func splitNewS3Endpoint(raw string) (endpoint, bucket string, pathStyle bool) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Scheme == "" || u.Host == "" {
		return raw, "", true
	}
	path := strings.Trim(u.Path, "/")
	if path != "" {
		base := *u
		base.Path = strings.TrimSuffix(u.Path, "/"+path)
		base.RawPath = ""
		base.RawQuery = ""
		base.Fragment = ""
		return strings.TrimRight(base.String(), "/"), path, true
	}
	host := u.Hostname()
	if idx := strings.IndexByte(host, '.'); idx > 0 && strings.Count(host, ".") >= 2 {
		bucket = host[:idx]
		rest := host[idx+1:]
		if port := u.Port(); port != "" {
			replaced := *u
			replaced.Host = rest + ":" + port
			return replaced.String(), bucket, false
		}
		replaced := *u
		replaced.Host = rest
		return replaced.String(), bucket, false
	}
	return raw, "", true
}

// ── routing: userLevel（26.12.31）────────────────────────────────────────────

func normalizeXrayRoutingRules(fullConfig map[string]interface{}, new2631 bool) {
	if new2631 {
		return
	}
	routing, ok := fullConfig["routing"].(map[string]interface{})
	if !ok {
		return
	}
	rules, ok := routing["rules"].([]interface{})
	if !ok {
		return
	}
	for _, raw := range rules {
		if rule, ok := raw.(map[string]interface{}); ok {
			delete(rule, "userLevel")
		}
	}
}
