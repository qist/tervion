package mcp

import (
	"context"
	"net/http"
	"testing"
)

func TestValidateCatalog(t *testing.T) {
	if err := ValidateCatalog(); err != nil {
		t.Fatalf("ValidateCatalog: %v", err)
	}
	if len(readOperations) != 25 {
		t.Fatalf("readOperations = %d, want 25", len(readOperations))
	}
}

// Server 暴露的工具集合必须与 Operation Catalog 的只读操作一一对应。
func TestRegisteredToolsMatchCatalog(t *testing.T) {
	fp := newFakePanel(t)
	cs := newTestSession(t, fp)
	res, err := cs.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatalf("ListTools: %v", err)
	}
	catalogReads := map[string]Operation{}
	for _, op := range readOperations {
		catalogReads[op.Tool] = op
	}
	if len(res.Tools) != len(catalogReads) {
		t.Fatalf("registered tools = %d, catalog reads = %d", len(res.Tools), len(catalogReads))
	}
	for _, tool := range res.Tools {
		op, ok := catalogReads[tool.Name]
		if !ok {
			t.Errorf("tool %q missing from Operation Catalog", tool.Name)
			continue
		}
		if op.ID != tool.Name || op.Grade != GradeRead || op.Method != http.MethodGet {
			t.Errorf("tool %q catalog mismatch: %+v", tool.Name, op)
		}
	}
}

func TestCatalogPathExpansion(t *testing.T) {
	p, err := expandOperationPath("get_node_status", 42)
	if err != nil || p != "/api/v1/node-servers/42/status" {
		t.Fatalf("expandOperationPath = %q, %v", p, err)
	}
	if _, err := expandOperationPath("get_node_status", 0); err == nil {
		t.Fatal("id=0 should be rejected")
	}
	if _, err := expandOperationPath("list_nodes", 1); err == nil {
		t.Fatal("static operation should not accept an object ID")
	}
	if p := operationPath("list_clients"); p != "/api/v1/clients" {
		t.Fatalf("operationPath = %q", p)
	}
}

// 未显式登记为 A/B 的写操作一律 C 级，C 级路径绝不放行到面板。
func TestGradeForWrite(t *testing.T) {
	gradeA := []string{
		"/api/v1/clients/1/suspend",
		"/api/v1/clients/42/restore",
	}
	for _, p := range gradeA {
		if g := gradeForWrite(http.MethodPost, p); g != GradeA {
			t.Errorf("POST %s => %s, want A", p, g)
		}
	}
	gradeC := []struct{ method, path string }{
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
		{http.MethodPost, "/api/v1/clients/1/reset-usage"},
	}
	for _, tc := range gradeC {
		if g := gradeForWrite(tc.method, tc.path); g != GradeC {
			t.Errorf("%s %s => %s, want C", tc.method, tc.path, g)
		}
	}
}
