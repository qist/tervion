package coreconfig

import (
	"encoding/json"
	"testing"
)

func TestSingboxVersionAtLeast(t *testing.T) {
	cases := []struct {
		version string
		want    string
		ok      bool
	}{
		{"", singboxBeta5MinVersion, false},
		{"unknown", singboxBeta5MinVersion, false},
		{"1.14.11", singboxBeta5MinVersion, false},
		{"1.14.11", singboxOnDemandMinVersion, false},
		{"1.15.0-alpha.1", singboxOnDemandMinVersion, true},
		{"1.15.0-alpha.2", singboxTunStackMinVersion, false},
		{"1.15.0-alpha.9-cf.1", singboxTunStackMinVersion, true},
		{"1.15.0-alpha.9-cf.1", singboxTLSFragmentMinVersion, false},
		{"1.15.0-alpha.9-cf.1", singboxBeta5MinVersion, false},
		{"1.15.0-beta.1", singboxTLSFragmentMinVersion, false},
		{"1.15.0-beta.2", singboxTLSFragmentMinVersion, true},
		{"1.15.0-beta.2", singboxNaiveWindowMinVersion, false},
		{"1.15.0-beta.4", singboxNaiveWindowMinVersion, true},
		{"1.15.0-beta.4", singboxBeta5MinVersion, false},
		{"1.15.0-beta.5", singboxBeta5MinVersion, true},
		{"sing-box version 1.15.0-beta.5", singboxBeta5MinVersion, true},
		{"1.15.0", singboxBeta5MinVersion, true},
		{"1.16.0", singboxBeta5MinVersion, true},
		{"2.0.0", singboxBeta5MinVersion, true},
	}
	for _, tc := range cases {
		if got := singboxVersionAtLeast(tc.version, tc.want); got != tc.ok {
			t.Errorf("singboxVersionAtLeast(%q, %q) = %v, want %v", tc.version, tc.want, got, tc.ok)
		}
	}
}

func TestNormalizeSingboxBeta5MasqueContextID(t *testing.T) {
	// 旧字段 → beta.5 新字段（语义取反）
	cfg := map[string]interface{}{
		"endpoints": []interface{}{
			map[string]interface{}{"type": "masque-client", "tag": "m", "capsule_include_context_id": false},
			map[string]interface{}{"type": "masque-client", "tag": "m2", "capsule_include_context_id": true},
		},
	}
	NormalizeSingboxBeta5(cfg, "1.15.0-beta.5")
	eps := cfg["endpoints"].([]interface{})
	if eps[0].(map[string]interface{})["disable_capsule_context_id"] != true {
		t.Errorf("old false → disable true: %#v", eps[0])
	}
	if _, has := eps[0].(map[string]interface{})["capsule_include_context_id"]; has {
		t.Errorf("old key must be removed: %#v", eps[0])
	}
	if eps[1].(map[string]interface{})["disable_capsule_context_id"] != false {
		t.Errorf("old true → disable false: %#v", eps[1])
	}

	// beta.5 新字段 → 旧核心旧字段
	old := map[string]interface{}{
		"endpoints": []interface{}{
			map[string]interface{}{"type": "masque-client", "tag": "m", "disable_capsule_context_id": true},
		},
	}
	NormalizeSingboxBeta5(old, "1.15.0-alpha.9-cf.1")
	ep := old["endpoints"].([]interface{})[0].(map[string]interface{})
	if ep["capsule_include_context_id"] != false {
		t.Errorf("disable true → old false: %#v", ep)
	}
	if _, has := ep["disable_capsule_context_id"]; has {
		t.Errorf("new key must be removed on old core: %#v", ep)
	}
}

func TestNormalizeSingboxBeta5TailcatDERPServers(t *testing.T) {
	cfg := map[string]interface{}{
		"inbounds": []interface{}{
			map[string]interface{}{
				"type": "tailcat",
				"derp_servers": []interface{}{
					"derp.example.com",
					map[string]interface{}{"host": "derp2.example.com", "derp_port": 443, "cert_name": "derp2", "ipv4": "1.2.3.4", "ipv6": "::1"},
				},
			},
		},
	}
	NormalizeSingboxBeta5(cfg, "1.15.0-beta.5")
	servers := cfg["inbounds"].([]interface{})[0].(map[string]interface{})["derp_servers"].([]interface{})
	if servers[0] != "derp.example.com" {
		t.Errorf("string entry should be preserved: %#v", servers[0])
	}
	m := servers[1].(map[string]interface{})
	if m["server"] != "derp2.example.com" || m["server_port"] != 443 {
		t.Errorf("old → new derp_servers = %#v", m)
	}
	tls, _ := m["tls"].(map[string]interface{})
	if tls["server_name"] != "derp2" {
		t.Errorf("cert_name → tls.server_name = %#v", m)
	}
	for _, key := range []string{"host", "derp_port", "cert_name", "ipv4", "ipv6"} {
		if _, has := m[key]; has {
			t.Errorf("deprecated key %q must be removed: %#v", key, m)
		}
	}

	// 反向：新字段 → 旧核心
	back := map[string]interface{}{
		"outbounds": []interface{}{
			map[string]interface{}{
				"type": "tailcat",
				"derp_servers": []interface{}{
					map[string]interface{}{"server": "derp.example.com", "server_port": 443, "stun_port": 3478, "tls": map[string]interface{}{"enabled": true, "server_name": "derp"}},
				},
			},
		},
	}
	NormalizeSingboxBeta5(back, "1.15.0-beta.1")
	b := back["outbounds"].([]interface{})[0].(map[string]interface{})["derp_servers"].([]interface{})[0].(map[string]interface{})
	if b["host"] != "derp.example.com" || b["derp_port"] != 443 || b["cert_name"] != "derp" {
		t.Errorf("new → old derp_servers = %#v", b)
	}
	for _, key := range []string{"server", "server_port", "stun_port", "tls"} {
		if _, has := b[key]; has {
			t.Errorf("new key %q must be removed on old core: %#v", key, b)
		}
	}
}

func TestNormalizeSingboxBeta5TailscaleDERP(t *testing.T) {
	newCfg := map[string]interface{}{
		"endpoints": []interface{}{
			map[string]interface{}{
				"type":                         "tailscale",
				"on_demand":                    true,
				"derp_region":                  301,
				"derp_servers":                 []interface{}{map[string]interface{}{"server": "derp.example.com", "server_port": 443}},
				"disable_control_derp_servers": true,
				"derp_dialer":                  map[string]interface{}{"detour": "proxy"},
				"wireguard_dialer":             map[string]interface{}{"bind_interface": "eth0"},
			},
		},
	}
	// beta.5 保留全部新字段
	keep := map[string]interface{}{
		"endpoints": []interface{}{
			map[string]interface{}{
				"type":                         "tailscale",
				"on_demand":                    true,
				"derp_region":                  301,
				"derp_servers":                 []interface{}{map[string]interface{}{"server": "derp.example.com", "server_port": 443}},
				"disable_control_derp_servers": true,
				"derp_dialer":                  map[string]interface{}{"detour": "proxy"},
				"wireguard_dialer":             map[string]interface{}{"bind_interface": "eth0"},
			},
		},
	}
	NormalizeSingboxBeta5(keep, "1.15.0-beta.5")
	kept := keep["endpoints"].([]interface{})[0].(map[string]interface{})
	for _, key := range []string{"on_demand", "derp_region", "derp_servers", "disable_control_derp_servers", "derp_dialer", "wireguard_dialer"} {
		if _, has := kept[key]; !has {
			t.Errorf("tailscale beta.5 field %q must be kept on beta.5: %#v", key, kept)
		}
	}
	if kept["on_demand"] != true || kept["derp_region"] != 301 || kept["disable_control_derp_servers"] != true {
		t.Errorf("tailscale beta.5 value changed: %#v", kept)
	}

	NormalizeSingboxBeta5(newCfg, "1.14.11")
	ep := newCfg["endpoints"].([]interface{})[0].(map[string]interface{})
	for _, key := range []string{"on_demand", "derp_region", "derp_servers", "disable_control_derp_servers", "derp_dialer", "wireguard_dialer"} {
		if _, has := ep[key]; has {
			t.Errorf("tailscale 1.15 field %q must be removed on 1.14: %#v", key, ep)
		}
	}

	// alpha.1 已支持 on_demand，但 beta.5 的 DERP 字段仍需剔除
	alpha := map[string]interface{}{
		"endpoints": []interface{}{
			map[string]interface{}{"type": "wireguard", "on_demand": true, "derp_region": 1},
		},
	}
	NormalizeSingboxBeta5(alpha, "1.15.0-alpha.1")
	aep := alpha["endpoints"].([]interface{})[0].(map[string]interface{})
	if aep["on_demand"] != true {
		t.Errorf("on_demand must be kept on alpha.1: %#v", aep)
	}
}

func TestNormalizeSingboxBeta5TLSFragment(t *testing.T) {
	old := map[string]interface{}{
		"outbounds": []interface{}{
			map[string]interface{}{
				"type": "vless",
				"tls":  map[string]interface{}{"enabled": true, "fragment": true},
			},
			map[string]interface{}{
				"type": "trojan",
				"tls":  map[string]interface{}{"enabled": true, "record_fragment": true},
			},
		},
		"route": map[string]interface{}{
			"rules": []interface{}{
				map[string]interface{}{"action": "route-options", "tls_fragment": true},
				map[string]interface{}{"action": "route-options", "tls_record_fragment": true},
			},
		},
	}
	NormalizeSingboxBeta5(old, "1.15.0-beta.2")
	obs := old["outbounds"].([]interface{})
	if obs[0].(map[string]interface{})["tls"].(map[string]interface{})["fragment"] != "segment" {
		t.Errorf("fragment true → segment: %#v", obs[0])
	}
	if obs[1].(map[string]interface{})["tls"].(map[string]interface{})["fragment"] != "record" {
		t.Errorf("record_fragment → record: %#v", obs[1])
	}
	if _, has := obs[1].(map[string]interface{})["tls"].(map[string]interface{})["record_fragment"]; has {
		t.Errorf("record_fragment must be removed")
	}
	rules := old["route"].(map[string]interface{})["rules"].([]interface{})
	if rules[0].(map[string]interface{})["tls_fragment"] != "segment" {
		t.Errorf("tls_fragment true → segment: %#v", rules[0])
	}
	if rules[1].(map[string]interface{})["tls_fragment"] != "record" {
		t.Errorf("tls_record_fragment → record: %#v", rules[1])
	}

	// 反向：beta.2 字符串 → 旧核心布尔/record_fragment；disorder 回退 segment
	back := map[string]interface{}{
		"outbounds": []interface{}{
			map[string]interface{}{"type": "vless", "tls": map[string]interface{}{"fragment": "disorder"}},
			map[string]interface{}{"type": "trojan", "tls": map[string]interface{}{"fragment": "record"}},
		},
		"route": map[string]interface{}{
			"rules": []interface{}{
				map[string]interface{}{"action": "route-options", "tls_fragment": "record"},
			},
		},
	}
	NormalizeSingboxBeta5(back, "1.15.0-beta.1")
	ob0 := back["outbounds"].([]interface{})[0].(map[string]interface{})["tls"].(map[string]interface{})
	if ob0["fragment"] != true {
		t.Errorf("disorder → fragment true: %#v", ob0)
	}
	ob1 := back["outbounds"].([]interface{})[1].(map[string]interface{})["tls"].(map[string]interface{})
	if ob1["record_fragment"] != true || ob1["fragment"] != nil {
		t.Errorf("record → record_fragment true: %#v", ob1)
	}
	rule := back["route"].(map[string]interface{})["rules"].([]interface{})[0].(map[string]interface{})
	if rule["tls_record_fragment"] != true || rule["tls_fragment"] != nil {
		t.Errorf("tls_fragment record → tls_record_fragment true: %#v", rule)
	}
}

func TestNormalizeSingboxBeta5NaiveWindows(t *testing.T) {
	// beta.4：QUIC 改名；HTTP/2 复制连接窗口并把流窗口减半
	newCfg := map[string]interface{}{
		"outbounds": []interface{}{
			map[string]interface{}{"type": "naive", "quic": true, "quic_session_receive_window": "8MB"},
			map[string]interface{}{"type": "naive", "stream_receive_window": "8MB"},
		},
	}
	NormalizeSingboxBeta5(newCfg, "1.15.0-beta.4")
	obs := newCfg["outbounds"].([]interface{})
	q := obs[0].(map[string]interface{})
	if q["connection_receive_window"] != "8MB" || q["quic_session_receive_window"] != nil {
		t.Errorf("quic window rename = %#v", q)
	}
	h2 := obs[1].(map[string]interface{})
	if h2["connection_receive_window"] != "8MB" || h2["stream_receive_window"] != "4MB" {
		t.Errorf("http2 window split = %#v", h2)
	}

	// 反向：旧核心
	back := map[string]interface{}{
		"outbounds": []interface{}{
			map[string]interface{}{"type": "naive", "quic": true, "connection_receive_window": "8MB"},
			map[string]interface{}{"type": "naive", "connection_receive_window": "20MB"},
		},
	}
	NormalizeSingboxBeta5(back, "1.15.0-alpha.9-cf.1")
	q2 := back["outbounds"].([]interface{})[0].(map[string]interface{})
	if q2["quic_session_receive_window"] != "8MB" || q2["connection_receive_window"] != nil {
		t.Errorf("old quic window = %#v", q2)
	}
	h22 := back["outbounds"].([]interface{})[1].(map[string]interface{})
	if h22["stream_receive_window"] != "20MB" || h22["connection_receive_window"] != nil {
		t.Errorf("old http2 window = %#v", h22)
	}
}

func TestNormalizeSingboxBeta5WireguardTagOptionsAndTunStack(t *testing.T) {
	newCfg := map[string]interface{}{
		"inbounds": []interface{}{
			map[string]interface{}{"type": "tun", "stack": "system"},
		},
		"endpoints": []interface{}{
			map[string]interface{}{
				"type": "wireguard",
				"peers": []interface{}{
					map[string]interface{}{"public_key": "a", "allowed_ips": []string{"0.0.0.0/0"}},
					map[string]interface{}{"tag": "b", "public_key": "b", "allowed_ips": []string{"10.0.0.0/8"}},
				},
			},
		},
		"route": map[string]interface{}{
			"final": map[string]interface{}{"tag": "wg", "peer": "b"},
			"rules": []interface{}{
				map[string]interface{}{"ip_cidr": "10.0.0.0/8", "outbound": map[string]interface{}{"tag": "wg", "peer": "b"}},
			},
		},
	}
	NormalizeSingboxBeta5(newCfg, "1.15.0-beta.5")
	if _, has := newCfg["inbounds"].([]interface{})[0].(map[string]interface{})["stack"]; has {
		t.Errorf("tun stack must be removed on >= alpha.3")
	}
	peers := newCfg["endpoints"].([]interface{})[0].(map[string]interface{})["peers"].([]interface{})
	for _, raw := range peers {
		if _, has := raw.(map[string]interface{})["allowed_ips"]; has {
			t.Errorf("allowed_ips must be removed on >= beta.5: %#v", raw)
		}
	}
	if peers[1].(map[string]interface{})["tag"] != "b" {
		t.Errorf("peer tag must be kept on >= beta.5")
	}

	// 反向：旧核心不接受对象引用与 peer.tag
	old := map[string]interface{}{
		"inbounds": []interface{}{
			map[string]interface{}{"type": "tun", "stack": "system"},
		},
		"endpoints": []interface{}{
			map[string]interface{}{
				"type": "wireguard",
				"peers": []interface{}{
					map[string]interface{}{"tag": "b", "public_key": "b", "allowed_ips": []string{"10.0.0.0/8"}},
				},
			},
		},
		"route": map[string]interface{}{
			"final": map[string]interface{}{"tag": "wg", "peer": "b"},
			"rules": []interface{}{
				map[string]interface{}{"outbound": map[string]interface{}{"tag": "wg", "peer": "b"}},
			},
		},
	}
	NormalizeSingboxBeta5(old, "1.14.11")
	if old["inbounds"].([]interface{})[0].(map[string]interface{})["stack"] != "system" {
		t.Errorf("tun stack must be kept on < 1.15")
	}
	p := old["endpoints"].([]interface{})[0].(map[string]interface{})["peers"].([]interface{})[0].(map[string]interface{})
	if _, has := p["tag"]; has {
		t.Errorf("peer.tag must be removed on old core")
	}
	if old["route"].(map[string]interface{})["final"] != "wg" {
		t.Errorf("tag option final must become string: %#v", old["route"])
	}
	if old["route"].(map[string]interface{})["rules"].([]interface{})[0].(map[string]interface{})["outbound"] != "wg" {
		t.Errorf("tag option outbound must become string")
	}
}

func TestNormalizeSingboxBeta5NestedTagOptions(t *testing.T) {
	cfg := map[string]interface{}{
		"outbounds": []interface{}{
			map[string]interface{}{
				"type":    "selector",
				"tag":     "sel",
				"default": map[string]interface{}{"tag": "wg", "peer": "p1"},
				"outbounds": []interface{}{
					map[string]interface{}{"tag": "wg", "peer": "p1"},
					map[string]interface{}{"tag": "ts", "exit_node": "exit-a"},
					"direct",
				},
			},
			map[string]interface{}{
				"type":    "urltest",
				"tag":     "auto",
				"default": map[string]interface{}{"tag": "ts", "exit_node": "exit-b"},
				"outbounds": []interface{}{
					map[string]interface{}{"tag": "ts", "exit_node": "exit-b"},
				},
			},
		},
		"inbounds": []interface{}{
			map[string]interface{}{
				"type":    "shadowtls",
				"tag":     "st",
				"detour":  map[string]interface{}{"tag": "wg", "peer": "p1"},
				"version": 3,
				"handshake": map[string]interface{}{
					"server": "example.com",
					"detour": map[string]interface{}{"tag": "wg", "peer": "p1"},
				},
				"handshake_for_server_name": map[string]interface{}{
					"a.example": map[string]interface{}{
						"server": "a.example",
						"detour": map[string]interface{}{"tag": "ts", "exit_node": "exit-a"},
					},
				},
			},
			map[string]interface{}{
				"type":           "cloudflared",
				"tag":            "cfd",
				"token":          "tok",
				"control_dialer": map[string]interface{}{"detour": map[string]interface{}{"tag": "wg", "peer": "p1"}},
				"tunnel_dialer":  map[string]interface{}{"detour": map[string]interface{}{"tag": "ts", "exit_node": "exit-b"}},
			},
		},
		"route": map[string]interface{}{
			"rule_set": []interface{}{
				map[string]interface{}{
					"type":            "remote",
					"tag":             "rs",
					"url":             "https://example.com/a.srs",
					"download_detour": map[string]interface{}{"tag": "ts", "exit_node": "exit-a"},
				},
			},
		},
		"dns": map[string]interface{}{
			"servers": []interface{}{
				map[string]interface{}{
					"type":   "udp",
					"tag":    "dns",
					"detour": map[string]interface{}{"tag": "ts", "exit_node": "exit-b"},
				},
			},
		},
		"endpoints": []interface{}{
			map[string]interface{}{
				"type":             "tailscale",
				"tag":              "ts",
				"derp_dialer":      map[string]interface{}{"detour": map[string]interface{}{"tag": "wg", "peer": "p1"}},
				"wireguard_dialer": map[string]interface{}{"detour": map[string]interface{}{"tag": "wg", "peer": "p2"}},
			},
		},
	}
	NormalizeSingboxBeta5(cfg, "1.15.0-beta.5")
	sel := cfg["outbounds"].([]interface{})[0].(map[string]interface{})
	if _, ok := sel["default"].(map[string]interface{}); !ok {
		t.Errorf("beta.5 selector default must keep object: %#v", sel["default"])
	}
	if _, ok := sel["outbounds"].([]interface{})[0].(map[string]interface{}); !ok {
		t.Errorf("beta.5 selector members must keep objects: %#v", sel["outbounds"])
	}
	epB5 := cfg["endpoints"].([]interface{})[0].(map[string]interface{})
	if _, ok := epB5["derp_dialer"].(map[string]interface{})["detour"].(map[string]interface{}); !ok {
		t.Errorf("beta.5 endpoint dialer detour must keep object: %#v", epB5["derp_dialer"])
	}

	NormalizeSingboxBeta5(cfg, "1.14.11")
	sel = cfg["outbounds"].([]interface{})[0].(map[string]interface{})
	if sel["default"] != "wg" {
		t.Errorf("old selector default should downgrade to tag: %#v", sel["default"])
	}
	members := sel["outbounds"].([]interface{})
	if members[0] != "wg" || members[1] != "ts" || members[2] != "direct" {
		t.Errorf("old selector members should downgrade to tags: %#v", members)
	}
	ut := cfg["outbounds"].([]interface{})[1].(map[string]interface{})
	if ut["default"] != "ts" || ut["outbounds"].([]interface{})[0] != "ts" {
		t.Errorf("old urltest tag options should downgrade: %#v", ut)
	}
	ib := cfg["inbounds"].([]interface{})[0].(map[string]interface{})
	if ib["detour"] != "wg" {
		t.Errorf("inbound detour should downgrade: %#v", ib["detour"])
	}
	if ib["handshake"].(map[string]interface{})["detour"] != "wg" {
		t.Errorf("handshake detour should downgrade")
	}
	if ib["handshake_for_server_name"].(map[string]interface{})["a.example"].(map[string]interface{})["detour"] != "ts" {
		t.Errorf("handshake_for_server_name detour should downgrade")
	}
	rs := cfg["route"].(map[string]interface{})["rule_set"].([]interface{})[0].(map[string]interface{})
	if rs["download_detour"] != "ts" {
		t.Errorf("rule_set download_detour should downgrade: %#v", rs["download_detour"])
	}
	dnsSrv := cfg["dns"].(map[string]interface{})["servers"].([]interface{})[0].(map[string]interface{})
	if dnsSrv["detour"] != "ts" {
		t.Errorf("dns server detour should downgrade: %#v", dnsSrv["detour"])
	}
	cfd := cfg["inbounds"].([]interface{})[1].(map[string]interface{})
	if cfd["control_dialer"].(map[string]interface{})["detour"] != "wg" ||
		cfd["tunnel_dialer"].(map[string]interface{})["detour"] != "ts" {
		t.Errorf("cloudflared dialer detours should downgrade: %#v", cfd)
	}
	if _, has := cfg["endpoints"].([]interface{})[0].(map[string]interface{})["derp_dialer"]; has {
		t.Errorf("old tailscale should drop derp_dialer")
	}
}

func TestPrepareFullConfigSingboxVersionAware(t *testing.T) {
	base := func() map[string]interface{} {
		return map[string]interface{}{
			"log": map[string]interface{}{"level": "warn"},
			"inbounds": []interface{}{
				map[string]interface{}{"type": "tun", "tag": "tun-in", "address": []string{"172.18.0.1/30"}, "stack": "system"},
			},
			"outbounds": []interface{}{
				map[string]interface{}{
					"type": "naive", "tag": "naive-out", "quic": true,
					"quic_session_receive_window": "8MB",
					"tls":                         map[string]interface{}{"enabled": true, "record_fragment": true},
				},
			},
			"endpoints": []interface{}{
				map[string]interface{}{"type": "masque-client", "tag": "m", "capsule_include_context_id": false},
			},
		}
	}
	newData, err := PrepareFullConfig(PrepareFullConfigOptions{
		CoreType:    "singbox",
		CoreVersion: "1.15.0-beta.5",
		FullConfig:  base(),
	})
	if err != nil {
		t.Fatalf("prepare beta.5: %v", err)
	}
	var parsed map[string]interface{}
	if err := json.Unmarshal(newData, &parsed); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if _, has := parsed["inbounds"].([]interface{})[0].(map[string]interface{})["stack"]; has {
		t.Errorf("stack should be removed")
	}
	ob := parsed["outbounds"].([]interface{})[0].(map[string]interface{})
	if ob["connection_receive_window"] != "8MB" || ob["tls"].(map[string]interface{})["fragment"] != "record" {
		t.Errorf("beta.5 outbound = %#v", ob)
	}
	if parsed["endpoints"].([]interface{})[0].(map[string]interface{})["disable_capsule_context_id"] != true {
		t.Errorf("beta.5 endpoint = %#v", parsed["endpoints"])
	}

	oldData, err := PrepareFullConfig(PrepareFullConfigOptions{
		CoreType:    "singbox",
		CoreVersion: "1.14.11",
		FullConfig:  base(),
	})
	if err != nil {
		t.Fatalf("prepare 1.14.11: %v", err)
	}
	parsed = nil
	if err := json.Unmarshal(oldData, &parsed); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if parsed["inbounds"].([]interface{})[0].(map[string]interface{})["stack"] != "system" {
		t.Errorf("stack should be kept on 1.14")
	}
	ob = parsed["outbounds"].([]interface{})[0].(map[string]interface{})
	if ob["quic_session_receive_window"] != "8MB" || ob["tls"].(map[string]interface{})["record_fragment"] != true {
		t.Errorf("1.14 outbound = %#v", ob)
	}
	if parsed["endpoints"].([]interface{})[0].(map[string]interface{})["capsule_include_context_id"] != false {
		t.Errorf("1.14 endpoint = %#v", parsed["endpoints"])
	}
}

func TestNormalizeSingboxBeta7StripsNetBirdAndIPMatchPTRForOldCores(t *testing.T) {
	build := func() map[string]interface{} {
		return map[string]interface{}{
			"endpoints": []interface{}{
				map[string]interface{}{"type": "netbird", "tag": "nb-1", "setup_key": "k"},
				map[string]interface{}{"type": "wireguard", "tag": "wg-1"},
			},
			"dns": map[string]interface{}{
				"servers": []interface{}{
					map[string]interface{}{"type": "netbird", "tag": "nb-dns", "endpoint": "nb-1"},
					map[string]interface{}{"type": "udp", "tag": "dns-1", "server": "1.1.1.1"},
				},
				"rules": []interface{}{
					map[string]interface{}{"ip_match_ptr": true, "ip_cidr": []interface{}{"10.0.0.0/8"}, "server": "dns-1"},
					map[string]interface{}{
						"type": "logical", "mode": "and",
						"rules": []interface{}{map[string]interface{}{"ip_match_ptr": true, "ip_is_private": true}},
					},
				},
			},
		}
	}

	old := build()
	NormalizeSingboxBeta5(old, "sing-box 1.15.0-beta.5")
	for _, raw := range old["endpoints"].([]interface{}) {
		if raw.(map[string]interface{})["type"] == "netbird" {
			t.Fatalf("beta.5 should strip netbird endpoint: %#v", old["endpoints"])
		}
	}
	dnsOld := old["dns"].(map[string]interface{})
	for _, raw := range dnsOld["servers"].([]interface{}) {
		if raw.(map[string]interface{})["type"] == "netbird" {
			t.Fatalf("beta.5 should strip netbird DNS server: %#v", dnsOld["servers"])
		}
	}
	r0 := dnsOld["rules"].([]interface{})[0].(map[string]interface{})
	if _, has := r0["ip_match_ptr"]; has {
		t.Fatalf("beta.5 should strip ip_match_ptr: %#v", r0)
	}
	nested := dnsOld["rules"].([]interface{})[1].(map[string]interface{})["rules"].([]interface{})[0].(map[string]interface{})
	if _, has := nested["ip_match_ptr"]; has {
		t.Fatalf("beta.5 should strip nested ip_match_ptr: %#v", nested)
	}

	cur := build()
	NormalizeSingboxBeta5(cur, "sing-box 1.15.0-beta.7")
	foundNB := false
	for _, raw := range cur["endpoints"].([]interface{}) {
		if raw.(map[string]interface{})["type"] == "netbird" {
			foundNB = true
		}
	}
	if !foundNB {
		t.Fatal("beta.7 should keep netbird endpoint")
	}
	if _, has := cur["dns"].(map[string]interface{})["rules"].([]interface{})[0].(map[string]interface{})["ip_match_ptr"]; !has {
		t.Fatal("beta.7 should keep ip_match_ptr")
	}
}

func TestNormalizeSingboxBeta7StripsSSTPForOldCores(t *testing.T) {
	build := func() map[string]interface{} {
		return map[string]interface{}{
			"endpoints": []interface{}{
				map[string]interface{}{"type": "sstp-client", "tag": "ss-c"},
				map[string]interface{}{"type": "sstp-server", "tag": "ss-s"},
				map[string]interface{}{"type": "wireguard", "tag": "wg"},
			},
			"dns": map[string]interface{}{
				"servers": []interface{}{
					map[string]interface{}{"type": "sstp", "tag": "sstp-dns", "endpoint": "ss-c"},
					map[string]interface{}{"type": "udp", "tag": "udp-dns", "server": "1.1.1.1"},
				},
			},
		}
	}
	old := build()
	NormalizeSingboxBeta5(old, "sing-box 1.15.0-beta.1")
	if eps := old["endpoints"].([]interface{}); len(eps) != 1 {
		t.Fatalf("beta.1 should strip sstp endpoints: %#v", eps)
	}
	if servers := old["dns"].(map[string]interface{})["servers"].([]interface{}); len(servers) != 1 {
		t.Fatalf("beta.1 should strip sstp DNS server: %#v", servers)
	}
	cur := build()
	NormalizeSingboxBeta5(cur, "sing-box 1.15.0-beta.7")
	if eps := cur["endpoints"].([]interface{}); len(eps) != 3 {
		t.Fatalf("beta.7 should keep sstp endpoints: %#v", eps)
	}
	if servers := cur["dns"].(map[string]interface{})["servers"].([]interface{}); len(servers) != 2 {
		t.Fatalf("beta.7 should keep sstp DNS server: %#v", servers)
	}
}
