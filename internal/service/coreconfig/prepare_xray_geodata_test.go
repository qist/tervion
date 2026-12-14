package coreconfig

import (
	"os"
	"path/filepath"
	"testing"
)

func xrayGeoTestConfig() map[string]interface{} {
	return map[string]interface{}{
		"routing": map[string]interface{}{
			"rules": []interface{}{
				map[string]interface{}{
					"type":        "field",
					"ruleTag":     "preset-private-direct",
					"ip":          []interface{}{"geoip:private", "1.2.3.4/32"},
					"outboundTag": "direct",
				},
				map[string]interface{}{
					"type":        "field",
					"ruleTag":     "preset-ads-block",
					"domain":      []interface{}{"geosite:category-ads-all"},
					"outboundTag": "blocked",
				},
				map[string]interface{}{
					"type":        "field",
					"ruleTag":     "user-rule",
					"domain":      []interface{}{"domain:example.com", "geosite:cn"},
					"outboundTag": "direct",
				},
				map[string]interface{}{
					"type":        "field",
					"ruleTag":     "geo-only",
					"ip":          []interface{}{"geoip:cn"},
					"outboundTag": "direct",
				},
			},
		},
	}
}

func xrayGeoTestRules(t *testing.T, cfg map[string]interface{}) []interface{} {
	t.Helper()
	routing, _ := cfg["routing"].(map[string]interface{})
	if routing == nil {
		t.Fatal("routing missing")
	}
	rules, _ := routing["rules"].([]interface{})
	return rules
}

func TestDropMissingXrayGeoDataWithoutFiles(t *testing.T) {
	cfg := xrayGeoTestConfig()
	changed := DropMissingXrayGeoData(cfg, t.TempDir())
	if changed != 4 {
		t.Fatalf("changed = %d, want 4", changed)
	}
	rules := xrayGeoTestRules(t, cfg)
	if len(rules) != 2 {
		t.Fatalf("rules = %d, want 2 (ads/geo-only removed)", len(rules))
	}

	privateRule, _ := rules[0].(map[string]interface{})
	ips, _ := privateRule["ip"].([]interface{})
	hasPrivateCIDR := false
	hasOriginal := false
	for _, v := range ips {
		s, _ := v.(string)
		if s == "10.0.0.0/8" {
			hasPrivateCIDR = true
		}
		if s == "1.2.3.4/32" {
			hasOriginal = true
		}
		if s == "geoip:private" {
			t.Fatalf("geoip:private should be expanded, got %v", ips)
		}
	}
	if !hasPrivateCIDR || !hasOriginal {
		t.Fatalf("expanded ips = %v, want private CIDR + original", ips)
	}

	userRule, _ := rules[1].(map[string]interface{})
	domains, _ := userRule["domain"].([]interface{})
	if len(domains) != 1 || domains[0] != "domain:example.com" {
		t.Fatalf("domains = %v, want only domain:example.com", domains)
	}
}

func TestDropMissingXrayGeoDataKeepsGeoIPWhenPresent(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "geoip.dat"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg := xrayGeoTestConfig()
	changed := DropMissingXrayGeoData(cfg, dir)
	// geosite.dat 仍缺失：广告规则被删，用户规则去掉 geosite:cn。
	if changed != 2 {
		t.Fatalf("changed = %d, want 2", changed)
	}
	rules := xrayGeoTestRules(t, cfg)
	privateRule, _ := rules[0].(map[string]interface{})
	ips, _ := privateRule["ip"].([]interface{})
	if len(ips) != 2 || ips[0] != "geoip:private" {
		t.Fatalf("geoip rules should be untouched when geoip.dat exists, got %v", ips)
	}
}

func TestDropMissingXrayGeoDataNoopWhenBothPresent(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"geoip.dat", "geosite.dat"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	cfg := xrayGeoTestConfig()
	if changed := DropMissingXrayGeoData(cfg, dir); changed != 0 {
		t.Fatalf("changed = %d, want 0", changed)
	}
	if got := len(xrayGeoTestRules(t, cfg)); got != 4 {
		t.Fatalf("rules = %d, want 4", got)
	}
}

func TestDropMissingXrayGeoDataEmptyRulesDir(t *testing.T) {
	cfg := xrayGeoTestConfig()
	if changed := DropMissingXrayGeoData(cfg, ""); changed != 0 {
		t.Fatalf("changed = %d, want 0", changed)
	}
}
