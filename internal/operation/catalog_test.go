package operation

import (
	"net/http"
	"testing"
)

func TestCatalogValidate(t *testing.T) {
	if err := Validate(); err != nil {
		t.Fatalf("Validate: %v", err)
	}
	if len(ReadOperations()) != 25 {
		t.Fatalf("read operations = %d, want 25", len(ReadOperations()))
	}
	writes := 0
	for _, op := range All() {
		if op.Grade != GradeRead {
			writes++
		}
	}
	if writes != 10 {
		t.Fatalf("write operations = %d, want 10", writes)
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
}

func TestMatchWriteAndGrade(t *testing.T) {
	allowed := []struct {
		method, path, id string
	}{
		{http.MethodPost, "/api/v1/clients/1/suspend", "client.suspend"},
		{http.MethodPost, "/api/v1/clients/42/restore", "client.restore"},
		{http.MethodPost, "/api/v1/clients/7/reset-usage", "client.reset_usage"},
		{http.MethodPut, "/api/v1/clients/7", "client.update"},
		{http.MethodPost, "/api/v1/plan-templates", "plan_template.create"},
		{http.MethodPut, "/api/v1/plan-templates/3", "plan_template.update"},
		{http.MethodPost, "/api/v1/traffic-packs", "traffic_pack.create"},
		{http.MethodPut, "/api/v1/traffic-packs/4", "traffic_pack.update"},
		{http.MethodPost, "/api/v1/tickets/9/reply", "ticket.reply"},
		{http.MethodPost, "/api/v1/tickets/9/close", "ticket.close"},
	}
	for _, tc := range allowed {
		op, ok := MatchWrite(tc.method, tc.path)
		if !ok || op.ID != tc.id {
			t.Errorf("%s %s = %+v, %v; want %s", tc.method, tc.path, op, ok, tc.id)
		}
		if op.Grade != GradeA {
			t.Errorf("%s %s grade = %s, want A", tc.method, tc.path, op.Grade)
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
		{http.MethodPost, "/api/v1/runtime/apply"},
		{http.MethodPost, "/api/v1/backups/upload-restore"},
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
