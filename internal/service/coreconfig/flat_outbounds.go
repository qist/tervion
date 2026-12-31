package coreconfig

import "strings"

// Xray v26.12.22（#7505 / #7599）移除了代理出站的嵌套写法：
//   - VLESS/VMess: settings.vnext[0].{address,port,users[0].*}
//   - Trojan/Shadowsocks/SOCKS/HTTP: settings.servers[0].{address,port,...}
//
// 新写法是扁平 settings（address/port/id/password/method/user/pass 直接在 settings 下），
// Mux 也从出站顶层 mux 迁到 settings.multiplex（XDRIVE 池并发至少 128）。
//
// 面板数据库里的存量出站配置、链式链路的中间形状仍是嵌套格式；sing-box 转换
// （convertChainOutboundsToSingbox）也消费嵌套形状。因此在 PrepareFullConfig 输出
// xray 运行配置前按**目标核心版本**做双向归一：
//   - 核心 >= 26.12.22：旧参数 → 新参数（嵌套 → 扁平，mux → settings.multiplex），
//     并把 blackhole 出站迁移为 freedom 出站 + settings.firewall block 规则
//     （v26.12.22 起 blackhole 构建会打印弃用警告，提示迁移到 freedom + firewall）
//   - 核心更旧或未知：新参数 → 旧参数（扁平 → 嵌套，settings.multiplex → mux），
//     blackhole 保持原样
//
// 与 ApplyTransportMethodAlias（network ↔ method，门槛 26.7.11）使用同一套版本判断，
// 存储层无需数据迁移脚本。

// NormalizeXrayOutbounds 按目标核心版本把出站参数归一到该版本支持的写法。
func NormalizeXrayOutbounds(fullConfig map[string]interface{}, coreVersion string) {
	if fullConfig == nil {
		return
	}
	items, ok := fullConfig["outbounds"].([]interface{})
	if !ok {
		return
	}
	useFlat := SupportsFlatOutbounds(coreVersion)
	useFirewallBlock := SupportsFirewallBlock(coreVersion)
	for _, raw := range items {
		ob, ok := raw.(map[string]interface{})
		if !ok {
			continue
		}
		if useFirewallBlock {
			convertXrayBlackholeToFirewall(ob)
		}
		if useFlat {
			toFlatXrayOutboundSettings(ob)
		} else {
			toNestedXrayOutboundSettings(ob)
		}
	}
}

// convertXrayBlackholeToFirewall 把 blackhole 出站改写为 v26.12.22+ 的等价写法：
// freedom 出站 + settings.firewall 里一条全局 action=block 规则。
//
// 旧 blackhole 构建出的规则等价于：action=block、delay=0（不延迟）、logLevel=none
// （不打印日志）、reply 按 settings.response（none/http/custom）映射。
// 只在目标核心支持 firewall 时调用；存储层（DB/前端）仍保留 blackhole 协议。
func convertXrayBlackholeToFirewall(ob map[string]interface{}) {
	protocol, _ := ob["protocol"].(string)
	if !strings.EqualFold(strings.TrimSpace(protocol), "blackhole") {
		return
	}

	rule := map[string]interface{}{
		"action":   "block",
		"delay":    0,
		"logLevel": "none",
	}
	if settings, ok := ob["settings"].(map[string]interface{}); ok {
		if resp, ok := settings["response"].(map[string]interface{}); ok {
			typ, _ := resp["type"].(string)
			switch strings.ToLower(strings.TrimSpace(typ)) {
			case "":
			case "none":
				// 无响应体，保持旧 blackhole 的静默行为
			case "http":
				rule["reply"] = map[string]interface{}{"type": "http"}
			case "custom":
				data, _ := resp["customResponseData"].(string)
				rule["reply"] = map[string]interface{}{
					"type":               "custom",
					"customResponseData": data,
				}
			default:
				// 未知 response 类型原样带上，让核心照旧报错而不是静默吞掉
				rule["reply"] = map[string]interface{}{"type": typ}
			}
		}
	}

	ob["protocol"] = "freedom"
	ob["settings"] = map[string]interface{}{
		"firewall": []interface{}{rule},
	}
}

func toFlatXrayOutboundSettings(ob map[string]interface{}) {
	protocol, _ := ob["protocol"].(string)
	settings, ok := ob["settings"].(map[string]interface{})
	if !ok || settings == nil {
		return
	}

	switch protocol {
	case "vless", "vmess":
		if vnext := firstMapInSlice(settings["vnext"]); vnext != nil {
			copyFlatKeys(settings, vnext, "address", "port", "level", "email")
			if user := firstMapInSlice(vnext["users"]); user != nil {
				copyFlatKeys(settings, user, "id", "email", "flow", "encryption", "security", "experiments", "alterId")
			}
			delete(settings, "vnext")
		}
	case "trojan", "shadowsocks", "socks", "http":
		if server := firstMapInSlice(settings["servers"]); server != nil {
			copyFlatKeys(settings, server, "address", "port", "password", "method", "level", "email", "headers")
			if user := firstMapInSlice(server["users"]); user != nil {
				copyFlatKeys(settings, user, "user", "pass")
			}
			delete(settings, "servers")
		}
	}

	xdrive := isXDriveOutbound(ob)
	muxProtocol := protocol == "vless" || protocol == "vmess"

	// 顶层 mux（26.11.x 及更早）→ settings.multiplex（26.12.22+ 只认后者）。
	// 新核心会忽略顶层 mux 并打印弃用警告，因此无论是否迁移都移除。
	if mux, ok := ob["mux"].(map[string]interface{}); ok {
		if muxProtocol && settings["multiplex"] == nil {
			if enabled, _ := mux["enabled"].(bool); enabled {
				multiplex := map[string]interface{}{}
				if c, ok := asInt(mux["concurrency"]); ok {
					if c < 0 {
						c = 0
					}
					multiplex["maxInnerConns"] = c
				}
				if c, ok := asInt(mux["xudpConcurrency"]); ok {
					if c < 0 {
						c = 0
					}
					multiplex["xudpMaxInnerConns"] = c
				}
				if proxy := normalizeUDP443(mux["xudpProxyUDP443"], xdrive); proxy != "" {
					multiplex["xudpProxyUDP443"] = proxy
				}
				if len(multiplex) > 0 {
					settings["multiplex"] = multiplex
				}
			}
		}
		delete(ob, "mux")
	}

	if multiplex, ok := settings["multiplex"].(map[string]interface{}); ok {
		if !muxProtocol {
			delete(settings, "multiplex")
		} else {
			normalizeFlatMultiplex(multiplex, xdrive)
			if isMultiplexDisabled(multiplex) && !xdrive {
				delete(settings, "multiplex")
			}
		}
	}

	if xdrive {
		multiplex, ok := settings["multiplex"].(map[string]interface{})
		if !ok || multiplex == nil {
			multiplex = map[string]interface{}{}
			settings["multiplex"] = multiplex
		}
		ensureXDriveFlatMultiplex(multiplex)
	}
}

func toNestedXrayOutboundSettings(ob map[string]interface{}) {
	protocol, _ := ob["protocol"].(string)
	settings, ok := ob["settings"].(map[string]interface{})
	if !ok || settings == nil {
		return
	}

	switch protocol {
	case "vless", "vmess":
		if _, has := settings["vnext"]; !has && hasFlatAddressPort(settings) {
			entry := pickFlatKeys(settings, "address", "port", "level", "email")
			user := pickFlatKeys(settings, "id", "email", "flow", "encryption", "security", "experiments", "alterId")
			if len(user) > 0 {
				entry["users"] = []interface{}{user}
			}
			deleteFlatKeys(settings, "address", "port", "level", "email",
				"id", "flow", "encryption", "security", "experiments", "alterId")
			settings["vnext"] = []interface{}{entry}
		}
	case "trojan", "shadowsocks", "socks", "http":
		if _, has := settings["servers"]; !has && hasFlatAddressPort(settings) {
			server := pickFlatKeys(settings, "address", "port", "password", "method", "level", "email", "headers")
			user := pickFlatKeys(settings, "user", "pass")
			if len(user) > 0 {
				server["users"] = []interface{}{user}
			}
			deleteFlatKeys(settings, "address", "port", "password", "method", "level", "email", "headers", "user", "pass")
			settings["servers"] = []interface{}{server}
		}
	}

	xdrive := isXDriveOutbound(ob)
	muxProtocol := protocol == "vless" || protocol == "vmess"

	// settings.multiplex（26.12.22+）→ 顶层 mux（旧核心只认后者）。
	if multiplex, ok := settings["multiplex"].(map[string]interface{}); ok {
		delete(settings, "multiplex")
		if muxProtocol {
			maxInner := 0
			if v, ok := asInt(multiplex["maxInnerConns"]); ok {
				maxInner = v
			} else if v, ok := asInt(multiplex["concurrency"]); ok {
				maxInner = v
			}
			if maxInner < 0 {
				maxInner = 0
			}
			xudpInner := 0
			if v, ok := asInt(multiplex["xudpMaxInnerConns"]); ok {
				xudpInner = v
			} else if v, ok := asInt(multiplex["xudpConcurrency"]); ok {
				xudpInner = v
			}
			if xudpInner < 0 {
				xudpInner = 0
			}
			if maxInner == 0 && xudpInner == 0 {
				// 新核心两个池都为 0 时等价于禁用 mux（NormalizeConfig 返回 nil）。
				delete(ob, "mux")
			} else {
				mux := map[string]interface{}{
					"enabled":         true,
					"concurrency":     maxInner,
					"xudpConcurrency": xudpInner,
				}
				if proxy := normalizeUDP443(multiplex["xudpProxyUDP443"], xdrive); proxy != "" {
					mux["xudpProxyUDP443"] = proxy
				}
				ob["mux"] = mux
			}
		}
	} else if !muxProtocol {
		delete(settings, "multiplex")
	}

	if xdrive {
		mux, ok := ob["mux"].(map[string]interface{})
		if !ok || mux == nil {
			mux = map[string]interface{}{}
			ob["mux"] = mux
		}
		mux["enabled"] = true
		if c, ok := asInt(mux["concurrency"]); !ok || c < 128 {
			mux["concurrency"] = 128
		}
		if c, ok := asInt(mux["xudpConcurrency"]); ok && c < 0 {
			mux["xudpConcurrency"] = 0
		}
		if proxy, ok := mux["xudpProxyUDP443"]; ok {
			if normalized := normalizeUDP443(proxy, true); normalized != "" {
				mux["xudpProxyUDP443"] = normalized
			} else {
				mux["xudpProxyUDP443"] = "reject"
			}
		}
	}
}

// normalizeFlatMultiplex 把 settings.multiplex 的字段归一为新核心 v26.12.22 的 schema：
// maxInnerConns / xudpMaxInnerConns / maxReuseTimes / xudpMaxReuseTimes / xudpProxyUDP443。
// 同时兼容历史草稿里误写的 concurrency / xudpConcurrency / enabled。
func normalizeFlatMultiplex(multiplex map[string]interface{}, xdrive bool) {
	if _, has := multiplex["maxInnerConns"]; !has {
		if v, ok := asInt(multiplex["concurrency"]); ok {
			multiplex["maxInnerConns"] = v
		}
	}
	if _, has := multiplex["xudpMaxInnerConns"]; !has {
		if v, ok := asInt(multiplex["xudpConcurrency"]); ok {
			multiplex["xudpMaxInnerConns"] = v
		}
	}
	delete(multiplex, "concurrency")
	delete(multiplex, "xudpConcurrency")
	delete(multiplex, "enabled")

	for _, key := range []string{"maxInnerConns", "xudpMaxInnerConns", "maxReuseTimes", "xudpMaxReuseTimes"} {
		if v, ok := asInt(multiplex[key]); ok {
			if v < 0 {
				v = 0
			}
			multiplex[key] = v
		} else {
			delete(multiplex, key)
		}
	}
	if proxy, has := multiplex["xudpProxyUDP443"]; has {
		if normalized := normalizeUDP443(proxy, xdrive); normalized != "" {
			multiplex["xudpProxyUDP443"] = normalized
		} else {
			delete(multiplex, "xudpProxyUDP443")
		}
	}
}

func isMultiplexDisabled(multiplex map[string]interface{}) bool {
	maxInner, _ := asInt(multiplex["maxInnerConns"])
	xudpInner, _ := asInt(multiplex["xudpMaxInnerConns"])
	return maxInner <= 0 && xudpInner <= 0
}

func ensureXDriveFlatMultiplex(multiplex map[string]interface{}) {
	if c, ok := asInt(multiplex["maxInnerConns"]); !ok || c < 128 {
		multiplex["maxInnerConns"] = 128
	}
	if proxy, ok := multiplex["xudpProxyUDP443"]; ok {
		if normalized := normalizeUDP443(proxy, true); normalized != "" {
			multiplex["xudpProxyUDP443"] = normalized
		} else {
			multiplex["xudpProxyUDP443"] = "reject"
		}
	}
}

// normalizeUDP443 归一 xudpProxyUDP443：空串按 Xray 默认值 reject 处理，
// 未知值回退 reject；xdrive 不支持 skip（validateXDrive 会直接拒绝），同样回退 reject。
func normalizeUDP443(v interface{}, xdrive bool) string {
	s, _ := v.(string)
	switch s {
	case "":
		return ""
	case "reject", "allow":
		return s
	case "skip":
		if xdrive {
			return "reject"
		}
		return s
	default:
		return "reject"
	}
}

func isXDriveOutbound(ob map[string]interface{}) bool {
	ss, ok := ob["streamSettings"].(map[string]interface{})
	if !ok {
		return false
	}
	network, _ := ss["network"].(string)
	if network == "" {
		network, _ = ss["method"].(string)
	}
	return network == "xdrive"
}

func hasFlatAddressPort(settings map[string]interface{}) bool {
	_, hasAddr := settings["address"]
	_, hasPort := settings["port"]
	return hasAddr && hasPort
}

func pickFlatKeys(src map[string]interface{}, keys ...string) map[string]interface{} {
	out := map[string]interface{}{}
	copyFlatKeys(out, src, keys...)
	return out
}

func deleteFlatKeys(dst map[string]interface{}, keys ...string) {
	for _, k := range keys {
		delete(dst, k)
	}
}

// xrayChainFlatSettings 把链式出站设置（嵌套或扁平）统一摊平为单对象视图，
// 供 convertChainOutboundsToSingbox 读取，避免两种形状各写一套解析。
func xrayChainFlatSettings(settings map[string]interface{}) map[string]interface{} {
	if settings == nil {
		return nil
	}
	flat := make(map[string]interface{}, len(settings))
	for k, v := range settings {
		flat[k] = v
	}
	if vnext := firstMapInSlice(settings["vnext"]); vnext != nil {
		copyFlatKeys(flat, vnext, "address", "port")
		if user := firstMapInSlice(vnext["users"]); user != nil {
			copyFlatKeys(flat, user, "id", "flow", "security", "alterId")
		}
	}
	if server := firstMapInSlice(settings["servers"]); server != nil {
		copyFlatKeys(flat, server, "address", "port", "password", "method", "serverPorts", "obfs")
	}
	return flat
}

func firstMapInSlice(v interface{}) map[string]interface{} {
	switch items := v.(type) {
	case []interface{}:
		if len(items) > 0 {
			m, _ := items[0].(map[string]interface{})
			return m
		}
	case []map[string]interface{}:
		if len(items) > 0 {
			return items[0]
		}
	}
	return nil
}

func copyFlatKeys(dst, src map[string]interface{}, keys ...string) {
	for _, k := range keys {
		if v, ok := src[k]; ok && v != nil {
			if _, exists := dst[k]; !exists {
				dst[k] = v
			}
		}
	}
}

func asInt(v interface{}) (int, bool) {
	switch n := v.(type) {
	case int:
		return n, true
	case int32:
		return int(n), true
	case int64:
		return int(n), true
	case float32:
		return int(n), true
	case float64:
		return int(n), true
	default:
		return 0, false
	}
}
