package subscriptions

import (
	"testing"
	"time"

	"github.com/qist/tervion/internal/model/entity"
)

func TestPickDirectAccessDomainByLine(t *testing.T) {
	domains := []shareDomainEntry{
		{Type: "direct", Host: "telecom.example.com", Port: 443, LineTags: "telecom", ServerID: 2},
		{Type: "direct", Host: "unicom.example.com", Port: 8443, LineTags: "unicom,telecom", ServerIDs: "[2,11]"},
		{Type: "direct", Host: "other-server.example.com", Port: 443, LineTags: "telecom", ServerID: 3},
		{Type: "direct", Host: "generic.example.com", Port: 443},
		{Type: "direct", Host: "hk-cn2.example.com", Port: 9443, LineTags: "HK-CN2", ServerID: 2},
		{Type: "cf_domain", Host: "cf.example.com", Port: 443, LineTags: "telecom", ServerID: 2},
	}

	// 同一线路可能命中多个条目（随机取其一），验证每次都落在这两个之内的 server 2 条目上。
	seen := map[string]bool{}
	for i := 0; i < 20; i++ {
		got := pickDirectAccessDomainByLine(domains, "telecom", 2)
		if got == nil {
			t.Fatal("expected telecom match for server 2")
		}
		if got.Host != "telecom.example.com" && got.Host != "unicom.example.com" {
			t.Fatalf("unexpected host %q", got.Host)
		}
		seen[got.Host] = true
	}
	if len(seen) == 0 {
		t.Fatal("no candidate picked")
	}

	if got := pickDirectAccessDomainByLine(domains, "hk-cn2", 2); got == nil || got.Host != "hk-cn2.example.com" {
		t.Fatalf("case-insensitive custom line failed: %#v", got)
	}
	if got := pickDirectAccessDomainByLine(domains, "mobile", 2); got != nil {
		t.Fatalf("no mobile entry should match, got %q", got.Host)
	}
	if got := pickDirectAccessDomainByLine(domains, "telecom", 0); got != nil {
		t.Fatalf("global scope must not pick server-bound entries, got %q", got.Host)
	}
	if got := pickDirectAccessDomainByLine(domains, "", 2); got != nil {
		t.Fatalf("empty line must not pick, got %q", got.Host)
	}
	// 未打标签的通用入口不参与线路抢占。
	onlyGeneric := []shareDomainEntry{{Type: "direct", Host: "generic.example.com", Port: 443, ServerID: 2}}
	if got := pickDirectAccessDomainByLine(onlyGeneric, "telecom", 2); got != nil {
		t.Fatalf("untagged direct entry must not be picked by line, got %q", got.Host)
	}
}

func TestResolveAccessDomainWithLinePicksDirectEntry(t *testing.T) {
	domains := []shareDomainEntry{
		{Type: "direct", Host: "telecom.example.com", Port: 1443, Ports: []int{1443}, LineTags: "telecom", ServerID: 2},
		{Type: "direct", Host: "default.example.com", Port: 443, Ports: []int{443}, ServerID: 2},
	}
	cfg := map[string]interface{}{"_accessDomain": map[string]interface{}{
		"enabled": true, "type": "direct", "directDomain": "default.example.com",
	}}

	host, port, ok := resolveAccessDomainWithLine(cfg, 443, domains, "telecom", 2)
	if !ok || host != "telecom.example.com" || port != 1443 {
		t.Fatalf("got host=%q port=%d ok=%v", host, port, ok)
	}
	// 没有匹配线路 → 保持显式 directDomain。
	host, port, ok = resolveAccessDomainWithLine(cfg, 443, domains, "mobile", 2)
	if !ok || host != "default.example.com" || port != 443 {
		t.Fatalf("fallback got host=%q port=%d ok=%v", host, port, ok)
	}
	// 开关关闭 / 未传 line（line=""）→ 保持显式 directDomain。
	host, port, ok = resolveAccessDomainWithLine(cfg, 443, domains, "", 2)
	if !ok || host != "default.example.com" || port != 443 {
		t.Fatalf("no-line got host=%q port=%d ok=%v", host, port, ok)
	}
	// 显式入站端口模式仍然生效。
	cfgInbound := map[string]interface{}{"_accessDomain": map[string]interface{}{
		"enabled": true, "type": "direct", "directDomain": "default.example.com", "directPortMode": "inbound",
	}}
	_, port, ok = resolveAccessDomainWithLine(cfgInbound, 8443, domains, "telecom", 2)
	if !ok || port != 8443 {
		t.Fatalf("inbound port mode got port=%d ok=%v", port, ok)
	}
}

func TestApplyExternalNodeAccessDomainWithLineUsesGlobalTaggedEntry(t *testing.T) {
	domains := []shareDomainEntry{
		{Type: "direct", Host: "global-telecom.example.com", Port: 1443, Ports: []int{1443}, LineTags: "telecom"},
		{Type: "direct", Host: "server-bound.example.com", Port: 443, Ports: []int{443}, LineTags: "telecom", ServerID: 2},
	}
	n := &entity.ExternalNode{AccessDomainJSON: `{"enabled":true,"type":"direct","directDomain":"plain.example.com"}`}
	pm := map[string]interface{}{"server": "old.example.com", "port": float64(80)}

	applyExternalNodeAccessDomainWithLine(pm, n, domains, "telecom")
	if pm["server"] != "global-telecom.example.com" || pm["port"] != float64(1443) {
		t.Fatalf("line selection got server=%v port=%v", pm["server"], pm["port"])
	}

	// 无匹配线路 → 保持显式 directDomain 与其端口。
	pm2 := map[string]interface{}{"server": "old.example.com", "port": float64(80)}
	applyExternalNodeAccessDomainWithLine(pm2, n, domains, "mobile")
	if pm2["server"] != "plain.example.com" {
		t.Fatalf("fallback got server=%v", pm2["server"])
	}
}

func TestSelectMembersSaltIsIndependentAndStable(t *testing.T) {
	sub := &entity.Subscription{ID: 9}
	tmpl := &entity.PlanTemplate{SubNodeLimit: 3}
	members := make([]entity.NodeGroupMember, 20)
	for i := range members {
		members[i] = entity.NodeGroupMember{ID: int64(i + 1), InboundConfigID: int64(i + 1)}
	}
	now := time.Now()
	got1, _ := selectMembersForSubscriptionSalt(sub, tmpl, members, nil, now, "telecom")
	got2, _ := selectMembersForSubscriptionSalt(sub, tmpl, members, nil, now, "telecom")
	got3, _ := selectMembersForSubscriptionSalt(sub, tmpl, members, nil, now, "unicom")
	if len(got1) != 3 || len(got2) != 3 || len(got3) != 3 {
		t.Fatalf("unexpected selection lengths: %d %d %d", len(got1), len(got2), len(got3))
	}
	for i := range got1 {
		if got1[i].ID != got2[i].ID {
			t.Fatalf("same salt must be stable: %v vs %v", got1, got2)
		}
	}
	same := true
	for i := range got1 {
		if got1[i].ID != got3[i].ID {
			same = false
		}
	}
	if same {
		t.Log("note: different salts happened to produce same 3-member subset")
	}
	if memberSelectScoreSalt(1, 2, 3, "") != memberSelectScore(1, 2, 3) {
		t.Fatal("empty salt score must match legacy memberSelectScore")
	}
	if memberSelectScoreSalt(1, 2, 3, "telecom") == memberSelectScoreSalt(1, 2, 3, "unicom") {
		t.Fatal("different salts must produce different score")
	}
}
