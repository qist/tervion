package coreconfig

import (
	"strings"
	"testing"
)

func TestNormalizeXrayFinalmaskSudokuTsudoku(t *testing.T) {
	cfg := map[string]interface{}{
		"inbounds": []interface{}{
			map[string]interface{}{
				"streamSettings": map[string]interface{}{
					"finalmask": map[string]interface{}{
						"tcp": []interface{}{
							map[string]interface{}{
								"type": "sudoku",
								"settings": map[string]interface{}{
									"password":   "my-legacy-password",
									"ascii":      "prefer_entropy",
									"paddingMin": 2, "paddingMax": 7,
									"customTable": "xxppvvvv",
								},
							},
						},
						"udp": []interface{}{
							map[string]interface{}{"type": "turn", "settings": map[string]interface{}{"servers": []interface{}{}}},
						},
					},
				},
			},
		},
	}
	NormalizeXrayVersionedFeatures(cfg, "Xray 26.12.31")
	ss := cfg["inbounds"].([]interface{})[0].(map[string]interface{})["streamSettings"].(map[string]interface{})
	fm := ss["finalmask"].(map[string]interface{})
	tcp := fm["tcp"].([]interface{})[0].(map[string]interface{})
	if tcp["type"] != "tsudoku" {
		t.Fatalf("new core sudoku should become tsudoku: %#v", tcp)
	}
	s := tcp["settings"].(map[string]interface{})
	pw, _ := s["password"].(string)
	if !xrayUUIDRe(pw) {
		t.Fatalf("tsudoku password must be UUID, got %q", pw)
	}
	if s["lowEntropy"] != true {
		t.Fatalf("prefer_entropy should map lowEntropy=true: %#v", s)
	}
	if _, has := s["ascii"]; has {
		t.Fatalf("legacy ascii must be removed: %#v", s)
	}
	udp := fm["udp"].([]interface{})[0].(map[string]interface{})
	if udp["type"] != "turn" {
		t.Fatalf("turn should be kept for 26.12.31: %#v", udp)
	}

	// 旧核心：tsudoku → sudoku，turn 剥离
	old := map[string]interface{}{
		"inbounds": []interface{}{
			map[string]interface{}{
				"streamSettings": map[string]interface{}{
					"finalmask": map[string]interface{}{
						"tcp": []interface{}{
							map[string]interface{}{"type": "tsudoku", "settings": map[string]interface{}{"password": "2418d087-648d-4990-86e8-19dca1d006d3", "paddingRate": 0.2, "lowEntropy": true}},
						},
						"udp": []interface{}{
							map[string]interface{}{"type": "turn", "settings": map[string]interface{}{"servers": []interface{}{}}},
						},
					},
				},
			},
		},
	}
	NormalizeXrayVersionedFeatures(old, "Xray 26.11.9")
	fmOld := old["inbounds"].([]interface{})[0].(map[string]interface{})["streamSettings"].(map[string]interface{})["finalmask"].(map[string]interface{})
	tcpOld := fmOld["tcp"].([]interface{})[0].(map[string]interface{})
	if tcpOld["type"] != "sudoku" {
		t.Fatalf("old core tsudoku should become sudoku: %#v", tcpOld)
	}
	so := tcpOld["settings"].(map[string]interface{})
	if so["ascii"] != "prefer_entropy" {
		t.Fatalf("old core sudoku ascii mapping wrong: %#v", so)
	}
	if len(fmOld["udp"].([]interface{})) != 0 {
		t.Fatalf("turn should be stripped for old core: %#v", fmOld["udp"])
	}
}

func TestNormalizeXrayFreedomFirewall(t *testing.T) {
	build := func() map[string]interface{} {
		return map[string]interface{}{
			"outbounds": []interface{}{
				map[string]interface{}{
					"protocol": "freedom", "tag": "direct",
					"settings": map[string]interface{}{
						"finalRules": []interface{}{
							map[string]interface{}{
								"action": "block", "port": "25", "blockDelay": "30-60",
								"reply": map[string]interface{}{"type": "http"},
							},
						},
					},
				},
			},
		}
	}
	newCfg := build()
	NormalizeXrayVersionedFeatures(newCfg, "Xray 26.12.22")
	st := newCfg["outbounds"].([]interface{})[0].(map[string]interface{})["settings"].(map[string]interface{})
	if _, has := st["finalRules"]; has {
		t.Fatalf("new core should drop finalRules: %#v", st)
	}
	rules, _ := st["firewall"].([]interface{})
	if len(rules) != 1 {
		t.Fatalf("firewall missing: %#v", st)
	}
	r := rules[0].(map[string]interface{})
	if r["delay"] != "30-60" {
		t.Fatalf("blockDelay should become delay: %#v", r)
	}
	if r["reply"] == nil {
		t.Fatalf("new core reply should be kept: %#v", r)
	}

	oldCfg := build()
	NormalizeXrayVersionedFeatures(oldCfg, "Xray 26.11.9")
	stOld := oldCfg["outbounds"].([]interface{})[0].(map[string]interface{})["settings"].(map[string]interface{})
	if _, has := stOld["firewall"]; has {
		t.Fatalf("old core should not get firewall: %#v", stOld)
	}
	oldRules, _ := stOld["finalRules"].([]interface{})
	if len(oldRules) != 1 {
		t.Fatalf("old core finalRules lost: %#v", stOld)
	}
	or := oldRules[0].(map[string]interface{})
	if _, has := or["reply"]; has {
		t.Fatalf("old core finalRules must strip reply: %#v", or)
	}
}

func TestNormalizeXrayXDriveEndpointBothWays(t *testing.T) {
	// 旧面板存量 → 新核心
	legacy := map[string]interface{}{
		"outbounds": []interface{}{
			map[string]interface{}{
				"tag": "x", "protocol": "vless",
				"streamSettings": map[string]interface{}{
					"xdriveSettings": map[string]interface{}{
						"service": "s3", "remoteFolder": "prefix-a",
						"s3": map[string]interface{}{
							"endpoint": "https://s3.example.com", "bucket": "bucket1", "region": "us-east-1", "pathStyle": true,
						},
					},
				},
			},
		},
	}
	NormalizeXrayVersionedFeatures(legacy, "Xray 26.12.31")
	xs := legacy["outbounds"].([]interface{})[0].(map[string]interface{})["streamSettings"].(map[string]interface{})["xdriveSettings"].(map[string]interface{})
	if xs["endpoint"] != "https://s3.example.com/bucket1" {
		t.Fatalf("legacy S3 endpoint migration wrong: %#v", xs)
	}
	if _, has := xs["remoteFolder"]; has {
		t.Fatalf("remoteFolder should be removed for new core: %#v", xs)
	}
	s3 := xs["s3"].(map[string]interface{})
	if s3["prefix"] != "prefix-a" || s3["region"] != "us-east-1" {
		t.Fatalf("s3 new schema wrong: %#v", s3)
	}
	for _, k := range []string{"endpoint", "bucket", "pathStyle"} {
		if _, has := s3[k]; has {
			t.Fatalf("legacy s3.%s should be removed: %#v", k, s3)
		}
	}

	// 新核心存储 → 旧核心
	newCfg := map[string]interface{}{
		"outbounds": []interface{}{
			map[string]interface{}{
				"tag": "x", "protocol": "vless",
				"streamSettings": map[string]interface{}{
					"xdriveSettings": map[string]interface{}{
						"service": "s3", "endpoint": "https://s3.example.com/bucket1",
						"s3": map[string]interface{}{"prefix": "prefix-a", "region": "us-east-1"},
					},
				},
			},
		},
	}
	NormalizeXrayVersionedFeatures(newCfg, "Xray 26.12.22")
	xsOld := newCfg["outbounds"].([]interface{})[0].(map[string]interface{})["streamSettings"].(map[string]interface{})["xdriveSettings"].(map[string]interface{})
	if xsOld["remoteFolder"] != "prefix-a" {
		t.Fatalf("old core remoteFolder should come from s3.prefix: %#v", xsOld)
	}
	if _, has := xsOld["endpoint"]; has {
		t.Fatalf("old core must not get endpoint: %#v", xsOld)
	}
	s3Old := xsOld["s3"].(map[string]interface{})
	if s3Old["endpoint"] != "https://s3.example.com" || s3Old["bucket"] != "bucket1" || s3Old["pathStyle"] != true {
		t.Fatalf("old core s3 split wrong: %#v", s3Old)
	}
}

func TestNormalizeXrayRoutingUserLevel(t *testing.T) {
	build := func() map[string]interface{} {
		return map[string]interface{}{
			"routing": map[string]interface{}{
				"rules": []interface{}{
					map[string]interface{}{"type": "field", "userLevel": "1,3-5", "outboundTag": "direct"},
				},
			},
		}
	}
	newCfg := build()
	NormalizeXrayVersionedFeatures(newCfg, "Xray 26.12.31")
	if _, has := newCfg["routing"].(map[string]interface{})["rules"].([]interface{})[0].(map[string]interface{})["userLevel"]; !has {
		t.Fatal("new core should keep userLevel")
	}
	oldCfg := build()
	NormalizeXrayVersionedFeatures(oldCfg, "Xray 26.12.22")
	if _, has := oldCfg["routing"].(map[string]interface{})["rules"].([]interface{})[0].(map[string]interface{})["userLevel"]; has {
		t.Fatal("old core should strip userLevel")
	}
}

func TestNormalizeXrayTsudokuPasswordDeterministic(t *testing.T) {
	a := legacySudokuPasswordToUUID("same-password")
	b := legacySudokuPasswordToUUID("same-password")
	if a != b || !xrayUUIDRe(a) {
		t.Fatalf("legacy password mapping must be deterministic UUID: %q %q", a, b)
	}
	if !strings.Contains(a, "-") {
		t.Fatalf("bad uuid: %q", a)
	}
}

func TestNormalizeXrayTsudokuSanitizesPassword(t *testing.T) {
	cfg := map[string]interface{}{
		"outbounds": []interface{}{
			map[string]interface{}{
				"tag": "x", "protocol": "vless",
				"streamSettings": map[string]interface{}{
					"finalmask": map[string]interface{}{
						"udp": []interface{}{
							map[string]interface{}{"type": "tsudoku", "settings": map[string]interface{}{"password": "not-a-uuid", "paddingRate": 2.0}},
						},
					},
				},
			},
		},
	}
	NormalizeXrayVersionedFeatures(cfg, "Xray 26.12.31")
	fm := cfg["outbounds"].([]interface{})[0].(map[string]interface{})["streamSettings"].(map[string]interface{})["finalmask"].(map[string]interface{})
	e := fm["udp"].([]interface{})[0].(map[string]interface{})
	s := e["settings"].(map[string]interface{})
	if pw, _ := s["password"].(string); !xrayUUIDRe(pw) {
		t.Fatalf("tsudoku password not sanitized to UUID: %#v", s)
	}
	if rate, _ := s["paddingRate"].(float64); rate != 1 {
		t.Fatalf("paddingRate should clamp to 1: %#v", s)
	}
}
