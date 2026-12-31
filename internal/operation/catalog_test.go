package operation

import (
	"net/http"
	"strings"
	"testing"
)

func operationHasID(op Operation) bool {
	for _, p := range op.Paths {
		if strings.Contains(p, ":id") {
			return true
		}
	}
	return false
}

// TestRequestDigestStability 确认 MCP 侧与面板侧对同一请求算出相同 digest，
// 且 body/path/target 任一变化都会改变 digest。
func TestRequestDigestStability(t *testing.T) {
	op, ok := ByID("client.update")
	if !ok {
		t.Fatal("client.update missing")
	}
	d1 := RequestDigest(op, "/api/v1/clients/9", `{"quota_bytes":1}`, 9)
	d2 := RequestDigest(op, "/api/v1/clients/9", `{"quota_bytes":1}`, 9)
	if d1 != d2 || len(d1) != 64 {
		t.Fatalf("digest not stable: %q vs %q", d1, d2)
	}
	if d3 := RequestDigest(op, "/api/v1/clients/9", `{"quota_bytes":2}`, 9); d3 == d1 {
		t.Fatal("body change must change digest")
	}
	if d3 := RequestDigest(op, "/api/v1/clients/9", `{"quota_bytes":1}`, 8); d3 == d1 {
		t.Fatal("target change must change digest")
	}
	noID, _ := ByID("system.maintenance.set")
	if got := TargetIDFromPath(noID, "/api/v1/system/maintenance"); got != 0 {
		t.Fatalf("ID-less op TargetIDFromPath = %d, want 0", got)
	}
	if got := TargetIDFromPath(op, "/api/v1/clients/9"); got != 9 {
		t.Fatalf("TargetIDFromPath = %d, want 9", got)
	}
}

func TestCatalogValidate(t *testing.T) {
	if err := Validate(); err != nil {
		t.Fatalf("Validate: %v", err)
	}
	if len(ReadOperations()) != 25 {
		t.Fatalf("read operations = %d, want 25", len(ReadOperations()))
	}
	writes := 0
	aGrade := 0
	for _, op := range All() {
		if op.Grade != GradeRead {
			writes++
		}
		if op.Grade == GradeA {
			aGrade++
		}
	}
	if writes != 17 {
		t.Fatalf("write operations = %d, want 17", writes)
	}
	if aGrade != 10 {
		t.Fatalf("A-grade operations = %d, want 10", aGrade)
	}
	for _, id := range []string{
		"client.suspend", "client.restore", "client.reset_usage", "client.update",
		"plan_template.create", "plan_template.update",
		"traffic_pack.create", "traffic_pack.update",
		"ticket.reply", "ticket.close",
	} {
		op, ok := ByID(id)
		if !ok || op.Grade != GradeA {
			t.Errorf("A-grade operation %q missing from catalog", id)
		}
	}
	for _, id := range []string{
		"system.maintenance.set", "backup.create", "certificate.renew",
		"geo_rules.sync_all", "runtime.apply", "runtime.rollback", "node.agent_update",
	} {
		op, ok := ByID(id)
		if !ok || op.Grade != GradeB {
			t.Errorf("B-grade operation %q missing from catalog", id)
		}
	}
}

func TestMatchWriteAndGrade(t *testing.T) {
	allowed := []struct {
		method, path, id string
		grade            Grade
	}{
		{http.MethodPost, "/api/v1/clients/1/suspend", "client.suspend", GradeA},
		{http.MethodPost, "/api/v1/clients/42/restore", "client.restore", GradeA},
		{http.MethodPost, "/api/v1/clients/7/reset-usage", "client.reset_usage", GradeA},
		{http.MethodPut, "/api/v1/clients/7", "client.update", GradeA},
		{http.MethodPost, "/api/v1/plan-templates", "plan_template.create", GradeA},
		{http.MethodPut, "/api/v1/plan-templates/3", "plan_template.update", GradeA},
		{http.MethodPost, "/api/v1/traffic-packs", "traffic_pack.create", GradeA},
		{http.MethodPut, "/api/v1/traffic-packs/4", "traffic_pack.update", GradeA},
		{http.MethodPost, "/api/v1/tickets/9/reply", "ticket.reply", GradeA},
		{http.MethodPost, "/api/v1/tickets/9/close", "ticket.close", GradeA},
		{http.MethodPut, "/api/v1/system/maintenance", "system.maintenance.set", GradeB},
		{http.MethodPost, "/api/v1/backups/create", "backup.create", GradeB},
		{http.MethodPost, "/api/v1/certificates/5/renew", "certificate.renew", GradeB},
		{http.MethodPost, "/api/v1/geo-rules/sync-all", "geo_rules.sync_all", GradeB},
		{http.MethodPost, "/api/v1/runtime/apply", "runtime.apply", GradeB},
		{http.MethodPost, "/api/v1/runtime/rollback", "runtime.rollback", GradeB},
		{http.MethodPost, "/api/v1/node-servers/6/update-agent", "node.agent_update", GradeB},
	}
	for _, tc := range allowed {
		op, ok := MatchWrite(tc.method, tc.path)
		if !ok || op.ID != tc.id {
			t.Errorf("%s %s = %+v, %v; want %s", tc.method, tc.path, op, ok, tc.id)
		}
		if op.Grade != tc.grade {
			t.Errorf("%s %s grade = %s, want %s", tc.method, tc.path, op.Grade, tc.grade)
		}
		if id := TargetIDFromPath(op, tc.path); operationHasID(op) && id == 0 {
			t.Errorf("%s %s TargetIDFromPath = 0, want the object id", tc.method, tc.path)
		}
	}

	denied := []struct{ method, path string }{
		{http.MethodPost, "/api/v1/clients/1/suspend/extra"},
		{http.MethodPost, "/api/v1/clients/abc/suspend"},
		{http.MethodDelete, "/api/v1/clients/1/suspend"},
		{http.MethodPut, "/api/v1/system/env-config"},
		{http.MethodPut, "/api/v1/system/db-config"},
		{http.MethodPut, "/api/v1/system/settings"},
		{http.MethodPost, "/api/v1/node-servers/1/sync"},
		{http.MethodPost, "/api/v1/node-servers/1/control_core"},
		{http.MethodPost, "/api/v1/backups/upload-restore"},
		{http.MethodPost, "/api/v1/runtime/disable-proxy"},
		{http.MethodGet, "/api/v1/certificates/export"},
		{http.MethodPost, "/api/v1/charge-orders/1/refund"},
		{http.MethodDelete, "/api/v1/users/1"},
		{http.MethodPost, "/api/v1/auth/api-tokens"},
		{http.MethodPost, "/api/v1/clients/1/renew"},
		{http.MethodPost, "/api/v1/clients/1/upgrade"},
		{http.MethodDelete, "/api/v1/clients/1"},
		{http.MethodPost, "/api/v1/tickets/1/assign"},
		{http.MethodDelete, "/api/v1/plan-templates/1"},
		{http.MethodDelete, "/api/v1/traffic-packs/1"},
	}
	for _, tc := range denied {
		if op, ok := MatchWrite(tc.method, tc.path); ok {
			t.Errorf("%s %s unexpectedly matched %s", tc.method, tc.path, op.ID)
		}
	}
}

func TestExpandPaths(t *testing.T) {
	op, _ := ByID("client.suspend")
	p, err := ExpandPath(op, 7)
	if err != nil || p != "/api/v1/clients/7/suspend" {
		t.Fatalf("ExpandPath = %q, %v", p, err)
	}
	ip, err := ExpandInspectPath(op, 7)
	if err != nil || ip != "/api/v1/clients/7" {
		t.Fatalf("ExpandInspectPath = %q, %v", ip, err)
	}
	if _, err := ExpandPath(op, 0); err == nil {
		t.Fatal("id=0 must be rejected")
	}
	read, _ := ByID("list_nodes")
	if _, err := ExpandPath(read, 1); err == nil {
		t.Fatal("static operation must reject ExpandPath")
	}
}

func TestValidateReadPath(t *testing.T) {
	for _, p := range []string{
		"/api/v1/clients",
		"/api/v1/clients/1",
		"/api/v1/node-servers/1/status",
		"/api/v1/security/audit-events",
		"/api/v1/system/db-stats",
	} {
		if err := ValidateReadPath(p); err != nil {
			t.Errorf("ValidateReadPath(%q) = %v, want nil", p, err)
		}
	}
	for _, p := range []string{
		"/api/v1/auth/api-tokens",
		"/api/v1/users",
		"/api/v1/system/env-config",
		"/api/v1/system/db-config",
		"/api/v1/certificates/export",
		"/api/v1/node-servers/1/share-links",
		// Percent-encoded paths must never slip past the blocklist.
		"/api/v1/node-servers/1/%73hare-links",
		"/api/v1/system/%65nv-config",
		"/api/v1/node-servers/1/install%2Dscript",
		"/api/v1/clients\\1",
		"/api/v1/backups/list",
		"/api/v1/system/settings",
	} {
		if err := ValidateReadPath(p); err == nil {
			t.Errorf("ValidateReadPath(%q) = nil, want error", p)
		}
	}
}

func TestIsWriteOperation(t *testing.T) {
	for _, id := range []string{
		"client.suspend", "client.restore", "client.reset_usage", "client.update",
		"plan_template.create", "plan_template.update",
		"traffic_pack.create", "traffic_pack.update",
		"ticket.reply", "ticket.close",
		"system.maintenance.set", "backup.create", "certificate.renew",
		"geo_rules.sync_all", "runtime.apply", "runtime.rollback", "node.agent_update",
	} {
		if !IsWriteOperation(id) {
			t.Errorf("IsWriteOperation(%q) = false", id)
		}
	}
	for _, id := range []string{"get_client", "panel_api_get", "system.env_config", ""} {
		if IsWriteOperation(id) {
			t.Errorf("IsWriteOperation(%q) = true", id)
		}
	}
}
