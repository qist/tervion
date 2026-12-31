package coreconfig

import (
	"reflect"
	"testing"
)

func TestNormalizeXrayOutboundsNestedToFlat(t *testing.T) {
	cfg := map[string]interface{}{
		"outbounds": []interface{}{
			map[string]interface{}{
				"protocol": "vless", "tag": "v",
				"settings": map[string]interface{}{
					"vnext": []interface{}{map[string]interface{}{
						"address": "example.com", "port": 443,
						"users": []interface{}{map[string]interface{}{
							"id": "11111111-1111-1111-1111-111111111111", "flow": "xtls-rprx-vision", "encryption": "none",
						}},
					}},
				},
			},
			map[string]interface{}{
				"protocol": "vmess", "tag": "vm",
				"settings": map[string]interface{}{
					"vnext": []interface{}{map[string]interface{}{
						"address": "example.com", "port": 443,
						"users": []interface{}{map[string]interface{}{
							"id": "11111111-1111-1111-1111-111111111111", "security": "aes-128-gcm",
						}},
					}},
				},
			},
			map[string]interface{}{
				"protocol": "trojan", "tag": "t",
				"settings": map[string]interface{}{
					"servers": []interface{}{map[string]interface{}{
						"address": "example.com", "port": 443, "password": "pw",
					}},
				},
			},
			map[string]interface{}{
				"protocol": "shadowsocks", "tag": "ss",
				"settings": map[string]interface{}{
					"servers": []interface{}{map[string]interface{}{
						"address": "example.com", "port": 8388, "method": "aes-256-gcm", "password": "pw",
					}},
				},
			},
			map[string]interface{}{
				"protocol": "socks", "tag": "s",
				"settings": map[string]interface{}{
					"servers": []interface{}{map[string]interface{}{
						"address": "example.com", "port": 1080,
						"users": []interface{}{map[string]interface{}{"user": "u", "pass": "p"}},
					}},
				},
			},
			map[string]interface{}{
				"protocol": "http", "tag": "h",
				"settings": map[string]interface{}{
					"servers": []interface{}{map[string]interface{}{
						"address": "example.com", "port": 8080,
						"users": []interface{}{map[string]interface{}{"user": "u", "pass": "p"}},
					}},
				},
			},
		},
	}
	NormalizeXrayOutbounds(cfg, "Xray 26.12.22")
	obs := cfg["outbounds"].([]interface{})

	want := []map[string]interface{}{
		{"address": "example.com", "port": 443, "id": "11111111-1111-1111-1111-111111111111", "flow": "xtls-rprx-vision", "encryption": "none"},
		{"address": "example.com", "port": 443, "id": "11111111-1111-1111-1111-111111111111", "security": "aes-128-gcm"},
		{"address": "example.com", "port": 443, "password": "pw"},
		{"address": "example.com", "port": 8388, "method": "aes-256-gcm", "password": "pw"},
		{"address": "example.com", "port": 1080, "user": "u", "pass": "p"},
		{"address": "example.com", "port": 8080, "user": "u", "pass": "p"},
	}
	for i, w := range want {
		got := obs[i].(map[string]interface{})["settings"]
		if !reflect.DeepEqual(got, w) {
			t.Errorf("outbound[%d] settings = %#v, want %#v", i, got, w)
		}
	}
}

func TestNormalizeXrayOutboundsNewCoreMuxMigration(t *testing.T) {
	newConfig := func() map[string]interface{} {
		return map[string]interface{}{
			"outbounds": []interface{}{
				map[string]interface{}{
					"protocol": "vless", "tag": "vless",
					"mux": map[string]interface{}{
						"enabled": true, "concurrency": 8, "xudpConcurrency": 4, "xudpProxyUDP443": "allow",
					},
					"settings": map[string]interface{}{
						"vnext": []interface{}{map[string]interface{}{
							"address": "example.com", "port": 443,
							"users": []interface{}{map[string]interface{}{
								"id": "11111111-1111-1111-1111-111111111111", "encryption": "none",
							}},
						}},
					},
				},
				map[string]interface{}{
					"protocol": "vmess", "tag": "vmess",
					"mux": map[string]interface{}{"enabled": true, "concurrency": 16},
					"settings": map[string]interface{}{
						"address": "example.com", "port": 443, "id": "11111111-1111-1111-1111-111111111111",
					},
				},
				map[string]interface{}{
					"protocol": "vless", "tag": "disabled",
					"mux": map[string]interface{}{"enabled": false, "concurrency": 8},
					"settings": map[string]interface{}{
						"address": "example.com", "port": 443, "id": "11111111-1111-1111-1111-111111111111", "encryption": "none",
					},
				},
				map[string]interface{}{
					"protocol": "vless", "tag": "xudp-only",
					"mux": map[string]interface{}{"enabled": true, "concurrency": -1, "xudpConcurrency": 4},
					"settings": map[string]interface{}{
						"address": "example.com", "port": 443, "id": "11111111-1111-1111-1111-111111111111", "encryption": "none",
					},
				},
				map[string]interface{}{
					"protocol": "vless", "tag": "xdrive-old-mux",
					"mux":            map[string]interface{}{"enabled": true, "concurrency": 8},
					"streamSettings": map[string]interface{}{"network": "xdrive"},
					"settings": map[string]interface{}{
						"address": "example.com", "port": 443, "id": "11111111-1111-1111-1111-111111111111",
						"encryption": "mlkem768x25519plus.native.1rtt.test",
					},
				},
				map[string]interface{}{
					"protocol": "vless", "tag": "xdrive-new-mux",
					"streamSettings": map[string]interface{}{"method": "xdrive"},
					"settings": map[string]interface{}{
						"address": "example.com", "port": 443, "id": "11111111-1111-1111-1111-111111111111",
						"encryption": "mlkem768x25519plus.native.1rtt.test",
						"multiplex": map[string]interface{}{
							"maxInnerConns": 8, "xudpMaxInnerConns": 8, "xudpProxyUDP443": "skip", "maxReuseTimes": 32,
						},
					},
				},
			},
		}
	}
	cfg := newConfig()
	NormalizeXrayOutbounds(cfg, "v26.12.22")
	obs := cfg["outbounds"].([]interface{})

	getMux := func(i int) map[string]interface{} {
		ob := obs[i].(map[string]interface{})
		if _, has := ob["mux"]; has {
			t.Errorf("outbound[%d] 新核心不应保留顶层 mux: %#v", i, ob)
		}
		settings := ob["settings"].(map[string]interface{})
		m, _ := settings["multiplex"].(map[string]interface{})
		if m != nil {
			for _, legacy := range []string{"concurrency", "xudpConcurrency", "enabled"} {
				if _, has := m[legacy]; has {
					t.Errorf("outbound[%d] multiplex 不应残留旧键 %q: %#v", i, legacy, m)
				}
			}
		}
		return m
	}

	if m := getMux(0); !reflect.DeepEqual(m, map[string]interface{}{
		"maxInnerConns": 8, "xudpMaxInnerConns": 4, "xudpProxyUDP443": "allow",
	}) {
		t.Errorf("vless old mux 迁移错误: %#v", m)
	}
	if s := obs[0].(map[string]interface{})["settings"].(map[string]interface{}); s["address"] != "example.com" || s["id"] != "11111111-1111-1111-1111-111111111111" {
		t.Errorf("扁平字段被破坏: %#v", s)
	}
	if m := getMux(1); !reflect.DeepEqual(m, map[string]interface{}{"maxInnerConns": 16}) {
		t.Errorf("vmess old mux 迁移错误: %#v", m)
	}
	if m := getMux(2); m != nil {
		t.Errorf("mux.enabled=false 不应生成 multiplex: %#v", m)
	}
	if m := getMux(3); !reflect.DeepEqual(m, map[string]interface{}{"maxInnerConns": 0, "xudpMaxInnerConns": 4}) {
		t.Errorf("负数并发应夹到 0 且保留 XUDP: %#v", m)
	}
	if m := getMux(4); m["maxInnerConns"] != 128 {
		t.Errorf("xdrive 旧 mux 迁移后 maxInnerConns = %v, want 128", m["maxInnerConns"])
	}
	if m := getMux(5); m["maxInnerConns"] != 128 || m["xudpMaxInnerConns"] != 8 ||
		m["xudpProxyUDP443"] != "reject" || m["maxReuseTimes"] != 32 {
		t.Errorf("xdrive 新 multiplex 归一错误: %#v", m)
	}
}

func TestNormalizeXrayOutboundsOldCoreReverseMigration(t *testing.T) {
	newConfig := func() map[string]interface{} {
		return map[string]interface{}{
			"outbounds": []interface{}{
				map[string]interface{}{
					"protocol": "vless", "tag": "v",
					"settings": map[string]interface{}{
						"address": "example.com", "port": 443,
						"id":   "11111111-1111-1111-1111-111111111111",
						"flow": "xtls-rprx-vision", "encryption": "none",
						"multiplex": map[string]interface{}{
							"maxInnerConns": 128, "xudpMaxInnerConns": 8, "xudpProxyUDP443": "allow",
							"maxReuseTimes": 32, "xudpMaxReuseTimes": 64,
						},
					},
				},
				map[string]interface{}{
					"protocol": "vmess", "tag": "vm",
					"settings": map[string]interface{}{
						"address": "example.com", "port": 443,
						"id": "11111111-1111-1111-1111-111111111111", "security": "aes-128-gcm",
						"multiplex": map[string]interface{}{"maxInnerConns": 4},
					},
				},
				map[string]interface{}{
					"protocol": "shadowsocks", "tag": "ss",
					"settings": map[string]interface{}{
						"address": "example.com", "port": 8388, "method": "aes-256-gcm", "password": "pw",
					},
				},
				map[string]interface{}{
					"protocol": "socks", "tag": "s",
					"settings": map[string]interface{}{
						"address": "example.com", "port": 1080, "user": "u", "pass": "p",
					},
				},
				map[string]interface{}{
					"protocol": "vless", "tag": "disabled-mux",
					"mux": map[string]interface{}{"enabled": true, "concurrency": 8},
					"settings": map[string]interface{}{
						"address": "example.com", "port": 443,
						"id": "11111111-1111-1111-1111-111111111111", "encryption": "none",
						"multiplex": map[string]interface{}{"maxInnerConns": 0, "xudpMaxInnerConns": 0, "xudpProxyUDP443": "reject"},
					},
				},
				map[string]interface{}{
					"protocol": "vless", "tag": "xdrive-mux",
					"streamSettings": map[string]interface{}{"network": "xdrive"},
					"settings": map[string]interface{}{
						"address": "example.com", "port": 443,
						"id":         "11111111-1111-1111-1111-111111111111",
						"encryption": "mlkem768x25519plus.native.1rtt.test",
						"multiplex": map[string]interface{}{
							"maxInnerConns": 4, "xudpMaxInnerConns": -5, "xudpProxyUDP443": "skip",
						},
					},
				},
				map[string]interface{}{
					"protocol": "vless", "tag": "xdrive-no-mux",
					"streamSettings": map[string]interface{}{"network": "xdrive"},
					"settings": map[string]interface{}{
						"address": "example.com", "port": 443,
						"id":         "11111111-1111-1111-1111-111111111111",
						"encryption": "mlkem768x25519plus.native.1rtt.test",
					},
				},
			},
		}
	}
	cfg := newConfig()
	NormalizeXrayOutbounds(cfg, "Xray 26.11.9 (Xray, Penetrates Everything.)")
	obs := cfg["outbounds"].([]interface{})

	v := obs[0].(map[string]interface{})
	vSettings := v["settings"].(map[string]interface{})
	if _, has := vSettings["multiplex"]; has {
		t.Fatalf("旧核心不应残留 settings.multiplex: %#v", vSettings)
	}
	vnext, _ := vSettings["vnext"].([]interface{})
	if len(vnext) != 1 {
		t.Fatalf("旧核心应输出 vnext: %#v", vSettings)
	}
	entry := vnext[0].(map[string]interface{})
	users, _ := entry["users"].([]interface{})
	if entry["address"] != "example.com" || entry["port"] != 443 || len(users) != 1 ||
		users[0].(map[string]interface{})["id"] != "11111111-1111-1111-1111-111111111111" ||
		users[0].(map[string]interface{})["encryption"] != "none" {
		t.Fatalf("vnext 迁移内容错误: %#v", vnext)
	}
	if _, has := vSettings["address"]; has {
		t.Fatalf("旧核心不应残留扁平字段: %#v", vSettings)
	}
	if mux, _ := v["mux"].(map[string]interface{}); !reflect.DeepEqual(mux, map[string]interface{}{
		"enabled": true, "concurrency": 128, "xudpConcurrency": 8, "xudpProxyUDP443": "allow",
	}) {
		t.Fatalf("旧核心顶层 mux 迁移错误: %#v", mux)
	}

	vm := obs[1].(map[string]interface{})
	vmSettings := vm["settings"].(map[string]interface{})
	vmVnext, _ := vmSettings["vnext"].([]interface{})
	if len(vmVnext) != 1 {
		t.Fatalf("vmess 旧核心应输出 vnext: %#v", vmSettings)
	}
	vmUsers, _ := vmVnext[0].(map[string]interface{})["users"].([]interface{})
	if len(vmUsers) != 1 || vmUsers[0].(map[string]interface{})["security"] != "aes-128-gcm" {
		t.Fatalf("vmess vnext 迁移错误: %#v", vmVnext)
	}
	if mux, _ := vm["mux"].(map[string]interface{}); mux["enabled"] != true || mux["concurrency"] != 4 || mux["xudpConcurrency"] != 0 {
		t.Fatalf("vmess 顶层 mux 迁移错误: %#v", mux)
	}

	ss := obs[2].(map[string]interface{})["settings"].(map[string]interface{})
	servers, _ := ss["servers"].([]interface{})
	if len(servers) != 1 || servers[0].(map[string]interface{})["method"] != "aes-256-gcm" {
		t.Fatalf("shadowsocks servers 迁移错误: %#v", ss)
	}

	s := obs[3].(map[string]interface{})["settings"].(map[string]interface{})
	sServers, _ := s["servers"].([]interface{})
	if len(sServers) != 1 {
		t.Fatalf("socks servers 迁移错误: %#v", s)
	}
	sUsers, _ := sServers[0].(map[string]interface{})["users"].([]interface{})
	if len(sUsers) != 1 || sUsers[0].(map[string]interface{})["user"] != "u" {
		t.Fatalf("socks user/pass 迁移错误: %#v", sServers)
	}

	disabled := obs[4].(map[string]interface{})
	if _, has := disabled["mux"]; has {
		t.Fatalf("disabled multiplex 应移除旧 mux: %#v", disabled)
	}

	xd := obs[5].(map[string]interface{})
	if _, has := xd["settings"].(map[string]interface{})["multiplex"]; has {
		t.Fatalf("旧核心不应残留 settings.multiplex: %#v", xd)
	}
	if mux, _ := xd["mux"].(map[string]interface{}); !reflect.DeepEqual(mux, map[string]interface{}{
		"enabled": true, "concurrency": 128, "xudpConcurrency": 0, "xudpProxyUDP443": "reject",
	}) {
		t.Fatalf("旧核心 xdrive mux 迁移错误: %#v", xd["mux"])
	}

	xdNoMux := obs[6].(map[string]interface{})
	if mux, _ := xdNoMux["mux"].(map[string]interface{}); mux["enabled"] != true || mux["concurrency"] != 128 {
		t.Fatalf("旧核心 xdrive 无 mux 应补默认 mux: %#v", xdNoMux["mux"])
	}
}

func TestNormalizeXrayOutboundsVersionBoundary(t *testing.T) {
	build := func() map[string]interface{} {
		return map[string]interface{}{"outbounds": []interface{}{
			map[string]interface{}{
				"protocol": "vless", "tag": "v",
				"settings": map[string]interface{}{
					"vnext": []interface{}{map[string]interface{}{
						"address": "example.com", "port": 443,
						"users": []interface{}{map[string]interface{}{"id": "11111111-1111-1111-1111-111111111111"}},
					}},
				},
			},
		}}
	}
	for _, tc := range []struct {
		version  string
		wantFlat bool
	}{
		{"Xray 26.12.21", false},
		{"Xray 26.12.22", true},
		{"Xray 26.12.23", true},
		{"Xray 27.1.1", true},
		{"", false},
		{"unknown", false},
	} {
		cfg := build()
		NormalizeXrayOutbounds(cfg, tc.version)
		settings := cfg["outbounds"].([]interface{})[0].(map[string]interface{})["settings"].(map[string]interface{})
		_, hasVnext := settings["vnext"]
		_, hasFlat := settings["address"]
		if tc.wantFlat && (hasVnext || !hasFlat) {
			t.Errorf("version %q 应为扁平格式: %#v", tc.version, settings)
		}
		if !tc.wantFlat && (!hasVnext || hasFlat) {
			t.Errorf("version %q 应为嵌套格式: %#v", tc.version, settings)
		}
	}
}

func TestConvertChainOutboundsToSingboxFlatSettings(t *testing.T) {
	in := []interface{}{
		map[string]interface{}{
			"protocol": "vless", "tag": "c1",
			"settings": map[string]interface{}{
				"address": "1.2.3.4", "port": 443,
				"id": "11111111-1111-1111-1111-111111111111", "flow": "xtls-rprx-vision",
			},
		},
		map[string]interface{}{
			"protocol": "hysteria2", "tag": "c2",
			"settings": map[string]interface{}{
				"address": "5.6.7.8", "port": 443, "password": "pw",
			},
		},
	}
	out := convertChainOutboundsToSingbox(in)
	first := out[0].(map[string]interface{})
	if first["server"] != "1.2.3.4" || first["server_port"] != 443 || first["flow"] != "xtls-rprx-vision" {
		t.Fatalf("vless 扁平链出站转换错误: %#v", first)
	}
	second := out[1].(map[string]interface{})
	if second["server"] != "5.6.7.8" || second["password"] != "pw" {
		t.Fatalf("hy2 扁平链出站转换错误: %#v", second)
	}
}

func TestNormalizeXrayOutboundsBlackholeToFirewall(t *testing.T) {
	build := func() map[string]interface{} {
		return map[string]interface{}{"outbounds": []interface{}{
			map[string]interface{}{"protocol": "blackhole", "tag": "blocked"},
			map[string]interface{}{
				"protocol": "blackhole", "tag": "blocked-http",
				"settings": map[string]interface{}{"response": map[string]interface{}{"type": "http"}},
			},
			map[string]interface{}{
				"protocol": "blackhole", "tag": "blocked-custom",
				"settings": map[string]interface{}{"response": map[string]interface{}{"type": "custom", "customResponseData": "Y3VzdG9t"}},
			},
			map[string]interface{}{"protocol": "freedom", "tag": "direct"},
		}}
	}

	cfg := build()
	NormalizeXrayOutbounds(cfg, "Xray 26.12.31")
	obs := cfg["outbounds"].([]interface{})

	for i, wantTag := range []string{"blocked", "blocked-http", "blocked-custom"} {
		ob := obs[i].(map[string]interface{})
		if ob["tag"] != wantTag {
			t.Fatalf("outbound %d tag = %v, want %v", i, ob["tag"], wantTag)
		}
		if ob["protocol"] != "freedom" {
			t.Fatalf("%s should migrate to freedom, got %#v", wantTag, ob["protocol"])
		}
		settings, ok := ob["settings"].(map[string]interface{})
		if !ok {
			t.Fatalf("%s missing settings: %#v", wantTag, ob)
		}
		fw, ok := settings["firewall"].([]interface{})
		if !ok || len(fw) != 1 {
			t.Fatalf("%s firewall rule wrong: %#v", wantTag, settings)
		}
		rule := fw[0].(map[string]interface{})
		if rule["action"] != "block" || rule["logLevel"] != "none" || rule["delay"] != 0 {
			t.Fatalf("%s firewall rule base fields wrong: %#v", wantTag, rule)
		}
		switch i {
		case 0:
			if _, has := rule["reply"]; has {
				t.Fatalf("plain blackhole should not carry reply: %#v", rule)
			}
		case 1:
			reply, _ := rule["reply"].(map[string]interface{})
			if reply["type"] != "http" {
				t.Fatalf("http response should map to reply type http: %#v", rule)
			}
		case 2:
			reply, _ := rule["reply"].(map[string]interface{})
			if reply["type"] != "custom" || reply["customResponseData"] != "Y3VzdG9t" {
				t.Fatalf("custom response should map to reply custom: %#v", rule)
			}
		}
	}
	if direct := obs[3].(map[string]interface{}); direct["protocol"] != "freedom" || direct["settings"] != nil {
		t.Fatalf("normal freedom outbound must stay untouched: %#v", direct)
	}

	// 旧核心或未知版本必须保留 blackhole，不能输出旧核心不认的 firewall 字段
	for _, version := range []string{"Xray 26.12.21", "Xray 26.11.9", "", "unknown"} {
		old := build()
		NormalizeXrayOutbounds(old, version)
		ob := old["outbounds"].([]interface{})[0].(map[string]interface{})
		if ob["protocol"] != "blackhole" {
			t.Errorf("version %q should keep blackhole, got %#v", version, ob)
		}
	}
}
