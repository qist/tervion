package coreconfig

// sing-box 1.15 预发布系列（alpha.3 → beta.5）引入了多处配置字段变更，
// 其中多数在 1.17.0 移除旧写法，而严格 JSON 解码（DisallowUnknownFields）
// 又意味着把新字段直接下发给旧核心会启动 FATAL。
//
// 与 xray 的 NormalizeXrayOutbounds 一致：存储层（core_configs /
// inbound_configs / outbound_configs / endpoint_configs 与前端表单）保持
// 单一形状，只在 PrepareFullConfig 输出运行配置前按**目标核心版本**双向归一：
//
//   - >= 1.15.0-alpha.1：端点移除 on_demand（WireGuard/Tailscale 等）
//   - >= 1.15.0-alpha.3：TUN 移除已废弃的 stack（1.17.0 移除）
//   - >= 1.15.0-beta.2：TLS 分片 fragment/tls_fragment 改为字符串
//     segment / disorder / record；record_fragment / tls_record_fragment 废弃
//   - >= 1.15.0-beta.4：Naive 统一 connection_receive_window；
//     quic_session_receive_window 废弃
//   - >= 1.15.0-beta.5：MASQUE capsule_include_context_id 改为
//     disable_capsule_context_id（语义取反）；Tailcat derp_servers 改为
//     server/server_port/stun_port/tls；WireGuard peers 废弃 allowed_ips、
//     引用支持 Tag Options（peer / exit_node）；Tailscale 新增自定义 DERP
//   - >= 1.15.0-beta.7：新增 NetBird endpoint / DNS server 与 DNS rule
//     ip_match_ptr；旧核心不认识这些类型/字段，必须剥离避免严格解码 FATAL
//
// 版本获取不到时不改写任何字段，保证存量配置不会被误转换。

import (
	"math"
	"regexp"
	"strconv"
	"strings"
)

const (
	singboxOnDemandMinVersion    = "1.15.0-alpha.1"
	singboxTunStackMinVersion    = "1.15.0-alpha.3"
	singboxTLSFragmentMinVersion = "1.15.0-beta.2"
	singboxNaiveWindowMinVersion = "1.15.0-beta.4"
	singboxBeta5MinVersion       = "1.15.0-beta.5"
	singboxBeta7MinVersion       = "1.15.0-beta.7"
)

var singboxVersionPattern = regexp.MustCompile(`(\d+)\.(\d+)\.(\d+)(?:-([0-9A-Za-z.-]+))?`)

type singboxSemver struct {
	major, minor, patch int
	pre                 string
	ok                  bool
}

func parseSingboxSemver(version string) singboxSemver {
	m := singboxVersionPattern.FindStringSubmatch(version)
	if len(m) < 4 {
		return singboxSemver{}
	}
	major, err1 := strconv.Atoi(m[1])
	minor, err2 := strconv.Atoi(m[2])
	patch, err3 := strconv.Atoi(m[3])
	if err1 != nil || err2 != nil || err3 != nil {
		return singboxSemver{}
	}
	pre := m[4]
	// Cloudflare 的 -cf.N 构建后缀不参与预发布顺序比较：
	// 1.15.0-alpha.9-cf.1 应按 1.15.0-alpha.9 判定。
	if idx := strings.Index(pre, "-cf."); idx >= 0 {
		pre = pre[:idx]
	}
	return singboxSemver{major: major, minor: minor, patch: patch, pre: pre, ok: true}
}

// compareSingboxPrerelease 按 SemVer 规则比较预发布段：正式版 > 预发布版，
// alpha < beta < rc，数字标识符小于字母标识符。
func compareSingboxPrerelease(a, b string) int {
	if a == b {
		return 0
	}
	if a == "" {
		return 1
	}
	if b == "" {
		return -1
	}
	as, bs := strings.Split(a, "."), strings.Split(b, ".")
	for i := 0; i < len(as) && i < len(bs); i++ {
		ai, aErr := strconv.Atoi(as[i])
		bi, bErr := strconv.Atoi(bs[i])
		switch {
		case aErr == nil && bErr == nil:
			if ai != bi {
				if ai < bi {
					return -1
				}
				return 1
			}
		case aErr == nil:
			return -1
		case bErr == nil:
			return 1
		default:
			if c := strings.Compare(as[i], bs[i]); c != 0 {
				return c
			}
		}
	}
	if len(as) < len(bs) {
		return -1
	}
	if len(as) > len(bs) {
		return 1
	}
	return 0
}

// SupportsSingboxBeta5 判断目标 sing-box 版本是否达到 1.15.0-beta.5。
func SupportsSingboxBeta5(version string) bool {
	return singboxVersionAtLeast(version, singboxBeta5MinVersion)
}

func singboxVersionAtLeast(version, want string) bool {
	got, min := parseSingboxSemver(version), parseSingboxSemver(want)
	if !got.ok || !min.ok {
		return false
	}
	if got.major != min.major {
		return got.major > min.major
	}
	if got.minor != min.minor {
		return got.minor > min.minor
	}
	if got.patch != min.patch {
		return got.patch > min.patch
	}
	return compareSingboxPrerelease(got.pre, min.pre) >= 0
}

// NormalizeSingboxBeta5 按目标核心版本把 sing-box 1.15 系列的新旧字段互转。
func NormalizeSingboxBeta5(fullConfig map[string]interface{}, coreVersion string) {
	if fullConfig == nil {
		return
	}
	if !parseSingboxSemver(coreVersion).ok {
		// 版本未知时不做任何改写，沿用存量形状（与 xray 版本归一一致）。
		return
	}
	alpha1 := singboxVersionAtLeast(coreVersion, singboxOnDemandMinVersion)
	alpha3 := singboxVersionAtLeast(coreVersion, singboxTunStackMinVersion)
	beta2 := singboxVersionAtLeast(coreVersion, singboxTLSFragmentMinVersion)
	beta4 := singboxVersionAtLeast(coreVersion, singboxNaiveWindowMinVersion)
	beta5 := singboxVersionAtLeast(coreVersion, singboxBeta5MinVersion)
	beta7 := singboxVersionAtLeast(coreVersion, singboxBeta7MinVersion)

	walkSingboxItems(fullConfig, func(itemType string, item map[string]interface{}) {
		if !alpha1 {
			// on_demand 自 1.15.0-alpha.1 引入（WireGuard/Tailscale/OpenVPN Client/OpenConnect）。
			delete(item, "on_demand")
		}
		switch itemType {
		case "tun":
			if alpha3 {
				delete(item, "stack")
			}
		case "masque-client":
			normalizeSingboxMasqueContextID(item, beta5)
		case "tailcat":
			normalizeSingboxDERPServers(item, beta5, true)
		case "tailscale":
			if !beta5 {
				for _, k := range []string{"derp_region", "disable_control_derp_servers", "derp_dialer", "wireguard_dialer"} {
					delete(item, k)
				}
			}
			normalizeSingboxDERPServers(item, beta5, false)
		case "naive":
			normalizeSingboxNaiveWindows(item, beta4)
		case "wireguard":
			normalizeSingboxWireguardPeers(item, beta5)
		case "masque-server":
			if !beta5 {
				if users, ok := item["users"].([]interface{}); ok {
					for _, raw := range users {
						if u, ok := raw.(map[string]interface{}); ok {
							delete(u, "allowed_routes")
						}
					}
				}
			}
		}

		if tls, ok := item["tls"].(map[string]interface{}); ok {
			normalizeSingboxTLSFragment(tls, beta2)
		}
		if !beta2 {
			// VPN 服务端 users.address 自 1.15.0-beta.2 引入。
			if users, ok := item["users"].([]interface{}); ok {
				for _, raw := range users {
					if u, ok := raw.(map[string]interface{}); ok {
						delete(u, "address")
					}
				}
			}
		}
		if !beta4 {
			delete(item, "connection_rotation_interval")
			if action, ok := item["action"].(string); ok && action == "resolve" {
				delete(item, "route_only")
			}
		}
	})

	normalizeSingboxRouteRules(fullConfig, beta2, beta4, beta7)
	normalizeSingboxTagOptions(fullConfig, beta5)
	normalizeSingboxBeta7(fullConfig, beta7, beta2)
}

// normalizeSingboxBeta7 处理 1.15.0-beta.7 新增的 NetBird 类型与 DNS 规则字段，
// 以及 1.15.0-beta.2 新增的 SSTP 端点/DNS：旧核心严格解码不认识这些类型/字段，
// 直接下发会启动 FATAL，因此按目标版本剥离。
func normalizeSingboxBeta7(fullConfig map[string]interface{}, beta7, beta2 bool) {
	if fullConfig == nil || (beta7 && beta2) {
		return
	}
	if eps, ok := fullConfig["endpoints"].([]interface{}); ok {
		kept := make([]interface{}, 0, len(eps))
		for _, raw := range eps {
			if m, ok := raw.(map[string]interface{}); ok {
				typ, _ := m["type"].(string)
				typ = strings.ToLower(strings.TrimSpace(typ))
				if !beta7 && typ == "netbird" {
					continue
				}
				if !beta2 && (typ == "sstp-client" || typ == "sstp-server") {
					continue
				}
			}
			kept = append(kept, raw)
		}
		fullConfig["endpoints"] = kept
	}
	if dns, ok := fullConfig["dns"].(map[string]interface{}); ok {
		if servers, ok := dns["servers"].([]interface{}); ok {
			kept := make([]interface{}, 0, len(servers))
			for _, raw := range servers {
				if m, ok := raw.(map[string]interface{}); ok {
					typ, _ := m["type"].(string)
					typ = strings.ToLower(strings.TrimSpace(typ))
					if !beta7 && typ == "netbird" {
						continue
					}
					if !beta2 && typ == "sstp" {
						continue
					}
				}
				kept = append(kept, raw)
			}
			dns["servers"] = kept
		}
	}
}

// normalizeSingboxTagOptions 递归处理所有引用位置（含嵌套 dialer / handshake / rule_set download_detour）。
// beta.5 起 outbound/final/detour/download_detour、selector/urltest 的 outbounds/default 支持 Tag Options 对象；
// 旧核心严格解码只接受 tag 字符串，统一降级为对象里的 tag。
func normalizeSingboxTagOptions(node interface{}, beta5 bool) {
	if beta5 || node == nil {
		return
	}
	switch n := node.(type) {
	case map[string]interface{}:
		for _, key := range []string{"detour", "outbound", "final", "download_detour"} {
			if v, ok := n[key]; ok {
				n[key] = normalizeSingboxTagOption(v)
			}
		}
		if itemType, _ := n["type"].(string); itemType == "selector" || itemType == "urltest" {
			if v, ok := n["default"]; ok {
				n["default"] = normalizeSingboxTagOption(v)
			}
			if members, ok := n["outbounds"].([]interface{}); ok {
				for i, m := range members {
					members[i] = normalizeSingboxTagOption(m)
				}
			}
		}
		for _, v := range n {
			normalizeSingboxTagOptions(v, false)
		}
	case []interface{}:
		for _, v := range n {
			normalizeSingboxTagOptions(v, false)
		}
	}
}

func walkSingboxItems(fullConfig map[string]interface{}, fn func(itemType string, item map[string]interface{})) {
	for _, section := range []string{"inbounds", "outbounds", "endpoints", "services"} {
		items, ok := fullConfig[section].([]interface{})
		if !ok {
			continue
		}
		for _, raw := range items {
			item, ok := raw.(map[string]interface{})
			if !ok {
				continue
			}
			itemType, _ := item["type"].(string)
			fn(itemType, item)
		}
	}
}

func normalizeSingboxRouteRules(fullConfig map[string]interface{}, beta2, beta4, beta7 bool) {
	for _, section := range []string{"route", "dns"} {
		root, ok := fullConfig[section].(map[string]interface{})
		if !ok {
			continue
		}
		rules, ok := root["rules"].([]interface{})
		if !ok {
			continue
		}
		for _, raw := range rules {
			rule, ok := raw.(map[string]interface{})
			if !ok {
				continue
			}
			normalizeSingboxRuleFragment(rule, beta2)
			if !beta2 {
				for _, k := range []string{"gateway_mac_address", "dns_server_address", "dns_search_domain"} {
					delete(rule, k)
				}
			}
			if !beta4 && rule["action"] == "resolve" {
				delete(rule, "route_only")
			}
			if !beta7 {
				stripSingboxIPMatchPTR(rule)
			}
		}
	}
}

// stripSingboxIPMatchPTR 递归删除 DNS 规则的 ip_match_ptr（含 logical 嵌套 rules）。
func stripSingboxIPMatchPTR(rule map[string]interface{}) {
	delete(rule, "ip_match_ptr")
	if children, ok := rule["rules"].([]interface{}); ok {
		for _, child := range children {
			if m, ok := child.(map[string]interface{}); ok {
				stripSingboxIPMatchPTR(m)
			}
		}
	}
}

func normalizeSingboxTagOption(v interface{}) interface{} {
	if m, ok := v.(map[string]interface{}); ok {
		if tag, ok := m["tag"].(string); ok && tag != "" {
			return tag
		}
	}
	return v
}

func normalizeSingboxMasqueContextID(item map[string]interface{}, beta5 bool) {
	old, hasOld := item["capsule_include_context_id"]
	newVal, hasNew := item["disable_capsule_context_id"]
	if beta5 {
		if hasNew {
			delete(item, "capsule_include_context_id")
			return
		}
		if hasOld {
			if b, ok := old.(bool); ok {
				item["disable_capsule_context_id"] = !b
			}
			delete(item, "capsule_include_context_id")
		}
		return
	}
	if hasNew {
		if b, ok := newVal.(bool); ok {
			item["capsule_include_context_id"] = !b
		}
		delete(item, "disable_capsule_context_id")
	}
}

// normalizeSingboxDERPServers 互转 Tailcat / Tailscale 的 derp_servers 元素。
// beta.5 起对象字段为 server/server_port/stun_port/tls；
// 旧 Tailcat 为 host/derp_port/cert_name/ipv4/ipv6；字符串元素两边通用。
func normalizeSingboxDERPServers(item map[string]interface{}, beta5, tailcat bool) {
	raw, ok := item["derp_servers"].([]interface{})
	if !ok {
		return
	}
	out := make([]interface{}, 0, len(raw))
	for _, entry := range raw {
		if _, ok := entry.(string); ok {
			out = append(out, entry)
			continue
		}
		m, ok := entry.(map[string]interface{})
		if !ok {
			out = append(out, entry)
			continue
		}
		switch {
		case beta5:
			if m["server"] == nil && m["host"] != nil {
				m["server"] = m["host"]
			}
			if m["server_port"] == nil && m["derp_port"] != nil {
				m["server_port"] = m["derp_port"]
			}
			if cert, ok := m["cert_name"].(string); ok && cert != "" {
				tls, _ := m["tls"].(map[string]interface{})
				if tls == nil {
					tls = map[string]interface{}{"enabled": true}
					m["tls"] = tls
				}
				if tls["server_name"] == nil {
					tls["server_name"] = cert
				}
			}
			delete(m, "host")
			delete(m, "derp_port")
			delete(m, "cert_name")
			delete(m, "ipv4")
			delete(m, "ipv6")
			if tls, ok := m["tls"].(map[string]interface{}); ok {
				normalizeSingboxTLSFragment(tls, true)
			}
			out = append(out, m)
		case tailcat:
			if m["host"] == nil && m["server"] != nil {
				m["host"] = m["server"]
			}
			if m["derp_port"] == nil && m["server_port"] != nil {
				m["derp_port"] = m["server_port"]
			}
			if tls, ok := m["tls"].(map[string]interface{}); ok {
				if sn, ok := tls["server_name"].(string); ok && sn != "" && m["cert_name"] == nil {
					m["cert_name"] = sn
				}
				delete(m, "tls")
			}
			delete(m, "server")
			delete(m, "server_port")
			delete(m, "stun_port")
			out = append(out, m)
		}
	}
	if beta5 || tailcat {
		item["derp_servers"] = out
	} else {
		// Tailscale 的 derp_servers 自 beta.5 才有，旧核心直接摘掉。
		delete(item, "derp_servers")
	}
}

func normalizeSingboxTLSFragment(tls map[string]interface{}, beta2 bool) {
	frag, hasFrag := tls["fragment"]
	rec, hasRec := tls["record_fragment"]
	if !hasFrag && !hasRec {
		return
	}
	if beta2 {
		if hasRec {
			if b, ok := rec.(bool); ok && b {
				if _, exists := tls["fragment"]; !exists {
					tls["fragment"] = "record"
				}
			}
			delete(tls, "record_fragment")
		}
		if b, ok := frag.(bool); ok {
			if b {
				tls["fragment"] = "segment"
			} else {
				delete(tls, "fragment")
			}
		}
		return
	}
	// 仅在出现 beta.2 字符串写法时反向迁移；旧核心原有的
	// fragment: true / record_fragment: true 直接保留。
	if s, ok := frag.(string); ok {
		delete(tls, "record_fragment")
		delete(tls, "fragment")
		switch s {
		case "record":
			tls["record_fragment"] = true
		case "segment", "disorder":
			// disorder 是 beta.2 新增，旧核心回退到 segment。
			tls["fragment"] = true
		}
	}
}

func normalizeSingboxRuleFragment(rule map[string]interface{}, beta2 bool) {
	frag, hasFrag := rule["tls_fragment"]
	rec, hasRec := rule["tls_record_fragment"]
	if !hasFrag && !hasRec {
		return
	}
	if beta2 {
		if hasRec {
			if b, ok := rec.(bool); ok && b {
				if _, exists := rule["tls_fragment"]; !exists {
					rule["tls_fragment"] = "record"
				}
			}
			delete(rule, "tls_record_fragment")
		}
		if b, ok := frag.(bool); ok {
			if b {
				rule["tls_fragment"] = "segment"
			} else {
				delete(rule, "tls_fragment")
			}
		}
		return
	}
	if s, ok := frag.(string); ok {
		delete(rule, "tls_record_fragment")
		delete(rule, "tls_fragment")
		switch s {
		case "record":
			rule["tls_record_fragment"] = true
		case "segment", "disorder":
			rule["tls_fragment"] = true
		}
	}
}

func normalizeSingboxNaiveWindows(item map[string]interface{}, beta4 bool) {
	isQuic, _ := item["quic"].(bool)
	conn, hasConn := item["connection_receive_window"]
	session, hasSession := item["quic_session_receive_window"]
	stream, hasStream := item["stream_receive_window"]
	if beta4 {
		if hasConn {
			delete(item, "quic_session_receive_window")
		} else if isQuic && hasSession {
			item["connection_receive_window"] = session
			delete(item, "quic_session_receive_window")
		} else if !isQuic && hasStream {
			item["connection_receive_window"] = stream
			if halved, ok := halveSingboxByteSize(stream); ok {
				item["stream_receive_window"] = halved
			} else {
				delete(item, "stream_receive_window")
			}
		} else if !isQuic && hasSession {
			item["connection_receive_window"] = session
			delete(item, "quic_session_receive_window")
		}
		return
	}
	if hasConn {
		delete(item, "connection_receive_window")
		if isQuic {
			if !hasSession {
				item["quic_session_receive_window"] = conn
			}
		} else if !hasStream {
			// 旧核心的 HTTP/2 stream_receive_window 是连接级窗口，
			// 与 beta.4 的 connection_receive_window 等价。
			item["stream_receive_window"] = conn
		}
	}
}

var singboxByteSizePattern = regexp.MustCompile(`(?i)^(\d+(?:\.\d+)?)\s*([KMGT]?i?B)?$`)

func halveSingboxByteSize(v interface{}) (string, bool) {
	s, ok := v.(string)
	if !ok {
		if n, ok := asInt(v); ok {
			return strconv.FormatFloat(float64(n)/2, 'f', -1, 64), true
		}
		return "", false
	}
	m := singboxByteSizePattern.FindStringSubmatch(strings.TrimSpace(s))
	if len(m) != 3 {
		return "", false
	}
	num, err := strconv.ParseFloat(m[1], 64)
	if err != nil || num <= 0 {
		return "", false
	}
	unit := m[2]
	if unit == "" {
		return strconv.FormatFloat(num/2, 'f', -1, 64), true
	}
	units := []string{"B", "KB", "MB", "GB", "TB"}
	mult := 1.0
	idx := 0
	for i, u := range units {
		if strings.EqualFold(unit, u) || strings.EqualFold(unit, strings.Replace(u, "B", "iB", 1)) {
			idx, mult = i, math.Pow(1024, float64(i))
			break
		}
	}
	bytes := num * mult / 2
	for idx > 0 && bytes < 1024 {
		idx--
		bytes *= 1024
	}
	base := units[idx]
	if strings.HasSuffix(unit, "iB") {
		base = strings.Replace(base, "B", "iB", 1)
	}
	return strings.TrimRight(strings.TrimRight(strconv.FormatFloat(bytes/math.Pow(1024, float64(idx)), 'f', 2, 64), "0"), ".") + base, true
}

func normalizeSingboxWireguardPeers(item map[string]interface{}, beta5 bool) {
	peers, ok := item["peers"].([]interface{})
	if !ok {
		return
	}
	for _, raw := range peers {
		peer, ok := raw.(map[string]interface{})
		if !ok {
			continue
		}
		if beta5 {
			// 1.15.0-beta.5 起由 peer tag + Tag Options 选择对端，allowed_ips 弃用。
			delete(peer, "allowed_ips")
		} else {
			// peer.tag 是 beta.5 新增字段，旧核心 strict decode 会 FATAL。
			delete(peer, "tag")
		}
	}
}
