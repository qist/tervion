package agent

import "testing"

// 探活拨号复用链式代理的出站转换：mihomo proxy map 必须能还原出
// 地址/端口/凭据/传输层（含 reality），否则探测结果与线上可用性不一致。
func TestBuildXrayOutboundFromMihomoProxy(t *testing.T) {
	pm := map[string]interface{}{
		"type":       "vless",
		"server":     "node.example.com",
		"port":       float64(443),
		"uuid":       "11111111-2222-3333-4444-555555555555",
		"flow":       "xtls-rprx-vision",
		"tls":        true,
		"servername": "cdn.example.com",
		"network":    "tcp",
		"reality-opts": map[string]interface{}{
			"public-key": "PUBKEY",
			"short-id":   "abcd",
		},
		"client-fingerprint": "chrome",
	}

	ob, err := BuildXrayOutboundFromMihomoProxy(pm)
	if err != nil {
		t.Fatalf("convert: %v", err)
	}
	if ob["protocol"] != "vless" {
		t.Fatalf("protocol = %v", ob["protocol"])
	}
	settings, _ := ob["settings"].(map[string]interface{})
	vnext, _ := settings["vnext"].([]map[string]interface{})
	if len(vnext) != 1 || vnext[0]["address"] != "node.example.com" || vnext[0]["port"] != 443 {
		t.Fatalf("vnext = %#v", vnext)
	}
	users, _ := vnext[0]["users"].([]map[string]interface{})
	if len(users) != 1 || users[0]["id"] != pm["uuid"] || users[0]["flow"] != "xtls-rprx-vision" {
		t.Fatalf("users = %#v", users)
	}

	ss, _ := ob["streamSettings"].(map[string]interface{})
	re, _ := ss["realitySettings"].(map[string]interface{})
	if ss["security"] != "reality" || re["publicKey"] != "PUBKEY" || re["shortId"] != "abcd" {
		t.Fatalf("streamSettings = %#v", ss)
	}
}

// 缺地址/协议时明确报错，避免生成空出站后静默探测失败。
func TestBuildXrayOutboundFromMihomoProxyRejectsIncomplete(t *testing.T) {
	if _, err := BuildXrayOutboundFromMihomoProxy(map[string]interface{}{"server": "a.example.com"}); err == nil {
		t.Fatal("missing type must error")
	}
	if _, err := BuildXrayOutboundFromMihomoProxy(map[string]interface{}{"type": "vless"}); err == nil {
		t.Fatal("missing server must error")
	}
}

// mihomo 的 network:http + http-opts 是裸 TCP 的 HTTP 头部伪装；
// 不能原样输出 network:"http"（Xray 26 已移除，会让探测临时核心直接启动失败），
// 必须转成 raw + rawSettings.header.type=http，并保留 method/path/Host。
func TestBuildXrayOutboundFromMihomoProxyHTTPHeaderObfuscation(t *testing.T) {
	pm := map[string]interface{}{
		"type":    "vless",
		"server":  "1.2.3.4",
		"port":    float64(20296),
		"uuid":    "11111111-2222-3333-4444-555555555555",
		"network": "http",
		"http-opts": map[string]interface{}{
			"method": "GET",
			"path":   []interface{}{"/"},
			"headers": map[string]interface{}{
				"Host":       []interface{}{"www.baidu.com"},
				"User-Agent": []interface{}{"Mozilla/5.0"},
			},
		},
	}
	ob, err := BuildXrayOutboundFromMihomoProxy(pm)
	if err != nil {
		t.Fatalf("convert: %v", err)
	}
	ss, _ := ob["streamSettings"].(map[string]interface{})
	if ss["network"] != "raw" {
		t.Fatalf("network = %v, want raw（不能是 Xray 26 已移除的 http）", ss["network"])
	}
	raw, _ := ss["rawSettings"].(map[string]interface{})
	header, _ := raw["header"].(map[string]interface{})
	if header == nil || header["type"] != "http" {
		t.Fatalf("rawSettings.header 缺失或类型不对: %#v", ss)
	}
	req, _ := header["request"].(map[string]interface{})
	if req == nil || req["method"] != "GET" {
		t.Fatalf("request 缺失或 method 不对: %#v", header)
	}
	paths, _ := req["path"].([]interface{})
	if len(paths) != 1 || paths[0] != "/" {
		t.Fatalf("request.path = %#v, want [\"/\"]", req["path"])
	}
	headers, _ := req["headers"].(map[string]interface{})
	host, _ := headers["Host"].([]interface{})
	if len(host) != 1 || host[0] != "www.baidu.com" {
		t.Fatalf("request.headers.Host = %#v, want [www.baidu.com]", headers["Host"])
	}
}
