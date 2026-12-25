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

// Server 暴露的只读工具必须与 Operation Catalog 的只读操作一一对应；
// 写工具（plan_change / confirm_change）必须标注为非只读。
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
	seenReads := map[string]bool{}
	seenWrites := map[string]bool{}
	for _, tool := range res.Tools {
		if op, ok := catalogReads[tool.Name]; ok {
			seenReads[tool.Name] = true
			if op.ID != tool.Name || op.Grade != GradeRead || op.Method != http.MethodGet {
				t.Errorf("tool %q catalog mismatch: %+v", tool.Name, op)
			}
			if tool.Annotations == nil || !tool.Annotations.ReadOnlyHint {
				t.Errorf("read tool %q must be annotated read-only", tool.Name)
			}
			continue
		}
		if tool.Name == "plan_change" || tool.Name == "confirm_change" {
			seenWrites[tool.Name] = true
			if tool.Annotations == nil || tool.Annotations.ReadOnlyHint {
				t.Errorf("write tool %q must not be annotated read-only", tool.Name)
			}
			if tool.Annotations != nil && tool.Annotations.DestructiveHint == nil {
				t.Errorf("write tool %q must declare destructiveHint", tool.Name)
			}
			continue
		}
		t.Errorf("tool %q missing from Operation Catalog", tool.Name)
	}
	if len(seenReads) != len(catalogReads) {
		t.Errorf("registered read tools = %d, catalog reads = %d", len(seenReads), len(catalogReads))
	}
	for _, want := range []string{"plan_change", "confirm_change"} {
		if !seenWrites[want] {
			t.Errorf("write tool %q is not registered", want)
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
