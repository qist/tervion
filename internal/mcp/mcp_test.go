package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestIsSensitiveKey(t *testing.T) {
	sensitive := []string{
		"password", "password_hash", "token", "access_token", "refresh_token", "token_hash",
		"key_content", "private_key", "private_key_pem", "totp_secret", "client_secret",
		"webhook_secret", "db_dsn", "jwt_secret", "api_key", "authorization", "plaintext",
		"recovery_codes", "cookie",
	}
	for _, k := range sensitive {
		if !isSensitiveKey(k) {
			t.Errorf("key %q should be sensitive", k)
		}
	}
	safe := []string{
		"id", "name", "token_masked", "token_prefix", "totp_enabled", "secret_configured",
		"key_type", "public_key", "cert_content", "status", "dsn_status", "user_id", "",
	}
	for _, k := range safe {
		if isSensitiveKey(k) {
			t.Errorf("key %q should not be sensitive", k)
		}
	}
}

func TestRedactValueDeepCopy(t *testing.T) {
	in := map[string]any{
		"items": []any{
			map[string]any{
				"id": float64(1), "token": "abc", "token_masked": "tv_***",
				"nested": map[string]any{"private_key": "pem-value", "name": "x"},
			},
		},
		"password": "",
	}
	out := redactValue(in).(map[string]any)

	item := out["items"].([]any)[0].(map[string]any)
	if item["token"] != "[REDACTED]" {
		t.Fatalf("token not redacted: %v", item["token"])
	}
	if item["token_masked"] != "tv_***" {
		t.Fatalf("non-secret metadata should be preserved: %v", item["token_masked"])
	}
	nested := item["nested"].(map[string]any)
	if nested["private_key"] != "[REDACTED]" || nested["name"] != "x" {
		t.Fatalf("nested redaction mismatch: %+v", nested)
	}
	if out["password"] != "" {
		t.Fatalf("empty secret should stay empty: %v", out["password"])
	}
	if in["items"].([]any)[0].(map[string]any)["token"] != "abc" {
		t.Fatalf("redactValue must not mutate the input map")
	}
}

func TestPathPolicy(t *testing.T) {
	normalizeCases := []struct {
		in      string
		want    string
		wantErr bool
	}{
		{"/clients", "/api/v1/clients", false},
		{"/api/v1/clients?x=1", "", true},
		{"/api/v1/clients#frag", "", true},
		{"https://evil.example/api/v1/clients", "", true},
		{"clients", "", true},
		{"/api/v1/../api/v1/clients", "", true},
		{"/api/v1//clients", "", true},
		{"/api/v1", "", true},
		{"", "", true},
	}
	for _, tc := range normalizeCases {
		got, err := normalizeAPIPath(tc.in)
		if tc.wantErr {
			if err == nil {
				t.Errorf("normalizeAPIPath(%q) should fail, got %q", tc.in, got)
			}
			continue
		}
		if err != nil || got != tc.want {
			t.Errorf("normalizeAPIPath(%q) = %q, %v; want %q", tc.in, got, err, tc.want)
		}
	}

	allowed := []string{
		"/api/v1/clients",
		"/api/v1/node-servers/1/status",
		"/api/v1/metrics/overview",
		"/api/v1/security/audit-events",
		"/api/v1/system/stats",
		"/api/v1/system/db-stats",
	}
	for _, p := range allowed {
		if err := validateReadPath(p); err != nil {
			t.Errorf("path %q should be allowed: %v", p, err)
		}
	}
	blocked := []string{
		"/api/v1/auth/api-tokens",
		"/api/v1/users",
		"/api/v1/system/env-config",
		"/api/v1/system/db-config",
		"/api/v1/system/config-file/xray",
		"/api/v1/certificates/export",
		"/api/v1/certificates/1/download",
		"/api/v1/node-servers/1/share-links",
		"/api/v1/node-servers/1/inbound-configs/2/share-links",
		"/api/v1/node-servers/1/install-script",
		"/api/v1/node-servers/1/bootstrap-cmd",
		"/api/v1/backups/list",
		"/api/v1/system/settings",
	}
	for _, p := range blocked {
		if err := validateReadPath(p); err == nil {
			t.Errorf("path %q should be blocked", p)
		}
	}
}

type fakePanel struct {
	mu           sync.Mutex
	calls        []string
	writeHeaders []string
	clientStatus string
	ts           *httptest.Server
}

func newFakePanel(t *testing.T) *fakePanel {
	t.Helper()
	fp := &fakePanel{clientStatus: "active"}
	fp.ts = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fp.mu.Lock()
		fp.calls = append(fp.calls, r.Method+" "+r.URL.RequestURI())
		if r.Method != http.MethodGet {
			fp.writeHeaders = append(fp.writeHeaders, r.Method+" "+r.URL.Path+" op="+r.Header.Get("X-Tervion-MCP-Operation-ID"))
		}
		fp.mu.Unlock()

		w.Header().Set("Content-Type", "application/json")
		if r.Header.Get("Authorization") != "Bearer tv_testtoken" {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = io.WriteString(w, `{"code":"INVALID_API_TOKEN","message":"bad token"}`)
			return
		}
		switch r.URL.Path {
		case "/api/v1/node-servers":
			_, _ = io.WriteString(w, `{"data":{"items":[{"id":1,"name":"node-a","token":"leak-me","token_masked":"tv_***"}],"total":1}}`)
		case "/api/v1/system/stats":
			_, _ = io.WriteString(w, `{"data":{"users":3,"jwt_secret":"topsecret","password_hash":"hash"}}`)
		case "/api/v1/node-servers/dashboard":
			_, _ = io.WriteString(w, `{"data":{"total":1,"nodes":[{"id":1,"name":"n1"}]}}`)
		case "/api/v1/clients":
			_, _ = io.WriteString(w, `{"data":{"items":[],"total":0}}`)
		case "/api/v1/clients/123":
			if r.Method != http.MethodGet {
				w.WriteHeader(http.StatusNotFound)
				_, _ = io.WriteString(w, `{"code":"NOT_FOUND","message":"not found"}`)
				return
			}
			fp.mu.Lock()
			status := fp.clientStatus
			fp.mu.Unlock()
			_, _ = fmt.Fprintf(w, `{"data":{"id":123,"email":"test@example.com","status":%q,"password":"leak"}}`, status)
		case "/api/v1/clients/123/suspend":
			if r.Method != http.MethodPost {
				w.WriteHeader(http.StatusNotFound)
				_, _ = io.WriteString(w, `{"code":"NOT_FOUND","message":"not found"}`)
				return
			}
			fp.mu.Lock()
			fp.clientStatus = "suspended"
			fp.mu.Unlock()
			_, _ = io.WriteString(w, `{"data":{"message":"client suspended"}}`)
		case "/api/v1/clients/123/restore":
			if r.Method != http.MethodPost {
				w.WriteHeader(http.StatusNotFound)
				_, _ = io.WriteString(w, `{"code":"NOT_FOUND","message":"not found"}`)
				return
			}
			fp.mu.Lock()
			fp.clientStatus = "active"
			fp.mu.Unlock()
			_, _ = io.WriteString(w, `{"data":{"message":"client restored"}}`)
		case "/api/v1/node-servers/checkup/summary":
			_, _ = io.WriteString(w, `{"data":[{"server_id":1,"summary":{"high":1,"warn":3}}]}`)
		default:
			w.WriteHeader(http.StatusNotFound)
			_, _ = io.WriteString(w, `{"code":"NOT_FOUND","message":"not found"}`)
		}
	}))
	t.Cleanup(fp.ts.Close)
	return fp
}

func (fp *fakePanel) snapshotCalls() []string {
	fp.mu.Lock()
	defer fp.mu.Unlock()
	out := make([]string, len(fp.calls))
	copy(out, fp.calls)
	return out
}

func (fp *fakePanel) snapshotWriteHeaders() []string {
	fp.mu.Lock()
	defer fp.mu.Unlock()
	out := make([]string, len(fp.writeHeaders))
	copy(out, fp.writeHeaders)
	return out
}

func (fp *fakePanel) currentClientStatus() string {
	fp.mu.Lock()
	defer fp.mu.Unlock()
	return fp.clientStatus
}

func newTestSession(t *testing.T, fp *fakePanel) *sdk.ClientSession {
	t.Helper()
	client := NewClient(fp.ts.URL, "tv_testtoken", false)
	srv := NewServer(client, "test")
	serverTransport, clientTransport := sdk.NewInMemoryTransports()
	ctx := context.Background()
	ss, err := srv.Connect(ctx, serverTransport, nil)
	if err != nil {
		t.Fatalf("server connect: %v", err)
	}
	t.Cleanup(func() { _ = ss.Close() })
	cli := sdk.NewClient(&sdk.Implementation{Name: "test-client", Version: "1.0"}, nil)
	cs, err := cli.Connect(ctx, clientTransport, nil)
	if err != nil {
		t.Fatalf("client connect: %v", err)
	}
	t.Cleanup(func() { _ = cs.Close() })
	return cs
}

func toolText(t *testing.T, res *sdk.CallToolResult) string {
	t.Helper()
	if len(res.Content) == 0 {
		t.Fatalf("tool result has no content")
	}
	tc, ok := res.Content[0].(*sdk.TextContent)
	if !ok {
		t.Fatalf("unexpected content type %T", res.Content[0])
	}
	return tc.Text
}

func TestServerToolAnnotations(t *testing.T) {
	fp := newFakePanel(t)
	cs := newTestSession(t, fp)
	res, err := cs.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatalf("ListTools: %v", err)
	}
	if len(res.Tools) < 20 {
		t.Fatalf("expected at least 20 tools, got %d", len(res.Tools))
	}
	readTools := map[string]bool{}
	for _, op := range readOperations {
		readTools[op.Tool] = true
	}
	writeTools := map[string]bool{"plan_change": true, "confirm_change": true}
	seen := map[string]bool{}
	for _, tool := range res.Tools {
		seen[tool.Name] = true
		if tool.Annotations == nil {
			t.Errorf("tool %q has no annotations", tool.Name)
			continue
		}
		if tool.Description == "" {
			t.Errorf("tool %q has no description", tool.Name)
		}
		if readTools[tool.Name] {
			if !tool.Annotations.ReadOnlyHint {
				t.Errorf("read tool %q must be marked read-only", tool.Name)
			}
			continue
		}
		if writeTools[tool.Name] {
			if tool.Annotations.ReadOnlyHint {
				t.Errorf("write tool %q must not be marked read-only", tool.Name)
			}
			continue
		}
		t.Errorf("unknown tool %q", tool.Name)
	}
	for _, want := range []string{
		"get_panel_overview", "list_nodes", "get_node", "get_node_status", "get_node_checkup",
		"list_node_inbounds", "list_node_outbounds", "list_clients", "get_client",
		"get_client_traffic_periods", "list_subscriptions", "get_subscription", "list_certificates",
		"get_metrics_overview", "list_audit_events", "list_subscription_access_logs",
		"get_system_maintenance", "get_database_stats", "panel_api_get",
		"plan_change", "confirm_change",
	} {
		if !seen[want] {
			t.Errorf("missing tool %q", want)
		}
	}
}

func TestToolCallsAndRedaction(t *testing.T) {
	fp := newFakePanel(t)
	cs := newTestSession(t, fp)
	ctx := context.Background()

	res, err := cs.CallTool(ctx, &sdk.CallToolParams{
		Name:      "list_nodes",
		Arguments: map[string]any{"limit": 5, "region": "HK"},
	})
	if err != nil {
		t.Fatalf("call list_nodes: %v", err)
	}
	if res.IsError {
		t.Fatalf("list_nodes returned error: %s", toolText(t, res))
	}
	text := toolText(t, res)
	if !strings.Contains(text, "node-a") || !strings.Contains(text, "token_masked") {
		t.Fatalf("list_nodes output unexpected: %s", text)
	}
	if strings.Contains(text, "leak-me") || !strings.Contains(text, "[REDACTED]") {
		t.Fatalf("list_nodes output was not redacted: %s", text)
	}
	calls := fp.snapshotCalls()
	if len(calls) != 1 || calls[0] != "GET /api/v1/node-servers?limit=5&region=HK" {
		t.Fatalf("unexpected panel calls: %v", calls)
	}

	res, err = cs.CallTool(ctx, &sdk.CallToolParams{Name: "get_panel_overview", Arguments: map[string]any{}})
	if err != nil {
		t.Fatalf("call get_panel_overview: %v", err)
	}
	if res.IsError {
		t.Fatalf("get_panel_overview returned error: %s", toolText(t, res))
	}
	text = toolText(t, res)
	if !strings.Contains(text, `"users"`) || !strings.Contains(text, `"nodes_dashboard"`) {
		t.Fatalf("overview output missing sections: %s", text)
	}
	if strings.Contains(text, "topsecret") {
		t.Fatalf("overview leaked secrets: %s", text)
	}
	var overview map[string]any
	if err := json.Unmarshal([]byte(text), &overview); err != nil {
		t.Fatalf("overview should be valid JSON: %v", err)
	}
	sys := overview["system"].(map[string]any)
	if sys["jwt_secret"] != "[REDACTED]" || sys["password_hash"] != "[REDACTED]" {
		t.Fatalf("overview secrets not redacted: %+v", sys)
	}
}

func TestNonObjectResponsesWrappedAsObject(t *testing.T) {
	fp := newFakePanel(t)
	cs := newTestSession(t, fp)
	ctx := context.Background()

	for _, call := range []*sdk.CallToolParams{
		{Name: "get_node_checkup_summary", Arguments: map[string]any{}},
		{Name: "panel_api_get", Arguments: map[string]any{"path": "/node-servers/checkup/summary"}},
	} {
		res, err := cs.CallTool(ctx, call)
		if err != nil {
			t.Fatalf("call %s: %v", call.Name, err)
		}
		if res.IsError {
			t.Fatalf("%s returned error: %s", call.Name, toolText(t, res))
		}
		text := toolText(t, res)
		var obj map[string]any
		if err := json.Unmarshal([]byte(text), &obj); err != nil {
			t.Fatalf("%s output must be a JSON object, got %s: %v", call.Name, text, err)
		}
		items, ok := obj["data"].([]any)
		if !ok || len(items) != 1 {
			t.Fatalf("%s output should wrap array as {data: [...]}, got %s", call.Name, text)
		}
	}
}

func TestPanelAPIGetPolicyAndErrors(t *testing.T) {
	fp := newFakePanel(t)
	cs := newTestSession(t, fp)
	ctx := context.Background()

	res, err := cs.CallTool(ctx, &sdk.CallToolParams{
		Name:      "panel_api_get",
		Arguments: map[string]any{"path": "/clients", "query": map[string]string{"status": "active"}},
	})
	if err != nil {
		t.Fatalf("call panel_api_get: %v", err)
	}
	if res.IsError {
		t.Fatalf("allowed panel_api_get errored: %s", toolText(t, res))
	}
	calls := fp.snapshotCalls()
	if len(calls) != 1 || calls[0] != "GET /api/v1/clients?status=active" {
		t.Fatalf("unexpected calls: %v", calls)
	}

	for _, path := range []string{"/system/env-config", "/node-servers/1/share-links", "/auth/api-tokens"} {
		res, err = cs.CallTool(ctx, &sdk.CallToolParams{
			Name:      "panel_api_get",
			Arguments: map[string]any{"path": path},
		})
		if err != nil {
			t.Fatalf("call panel_api_get(%s): %v", path, err)
		}
		if !res.IsError {
			t.Fatalf("blocked path %s should return tool error", path)
		}
	}
	if after := fp.snapshotCalls(); len(after) != 1 {
		t.Fatalf("blocked paths must not reach the panel; calls=%v", after)
	}

	res, err = cs.CallTool(ctx, &sdk.CallToolParams{
		Name:      "get_node",
		Arguments: map[string]any{"id": 0},
	})
	if err != nil {
		t.Fatalf("call get_node(0): %v", err)
	}
	if !res.IsError || !strings.Contains(toolText(t, res), "positive integer") {
		t.Fatalf("get_node(0) should fail validation, got error=%v text=%s", res.IsError, toolText(t, res))
	}
}

func TestClientErrorSurfacing(t *testing.T) {
	fp := newFakePanel(t)
	bad := NewClient(fp.ts.URL, "wrong-token", false)
	_, err := bad.Do(context.Background(), http.MethodGet, "/api/v1/system/stats", nil, nil)
	if err == nil || !strings.Contains(err.Error(), "INVALID_API_TOKEN") || !strings.Contains(err.Error(), "401") {
		t.Fatalf("expected API error with code and status, got %v", err)
	}
	empty := NewClient("", "", false)
	if _, err := empty.Do(context.Background(), http.MethodGet, "/api/v1/system/stats", nil, nil); err == nil {
		t.Fatalf("client without URL should fail")
	}
}

func TestPromptsAndResources(t *testing.T) {
	fp := newFakePanel(t)
	cs := newTestSession(t, fp)
	ctx := context.Background()

	prompts, err := cs.ListPrompts(ctx, nil)
	if err != nil {
		t.Fatalf("ListPrompts: %v", err)
	}
	names := map[string]bool{}
	for _, p := range prompts.Prompts {
		names[p.Name] = true
	}
	for _, want := range []string{"daily_inspection", "diagnose_node", "investigate_client"} {
		if !names[want] {
			t.Errorf("missing prompt %q", want)
		}
	}

	pr, err := cs.GetPrompt(ctx, &sdk.GetPromptParams{Name: "diagnose_node", Arguments: map[string]string{"node_id": "42"}})
	if err != nil {
		t.Fatalf("GetPrompt: %v", err)
	}
	tc, ok := pr.Messages[0].Content.(*sdk.TextContent)
	if !ok || !strings.Contains(tc.Text, "42") {
		t.Fatalf("diagnose_node prompt missing node id: %+v", pr.Messages[0].Content)
	}

	resources, err := cs.ListResources(ctx, nil)
	if err != nil {
		t.Fatalf("ListResources: %v", err)
	}
	if len(resources.Resources) < 2 {
		t.Fatalf("expected at least 2 resources, got %d", len(resources.Resources))
	}

	rr, err := cs.ReadResource(ctx, &sdk.ReadResourceParams{URI: "tervion://guide/overview"})
	if err != nil {
		t.Fatalf("ReadResource guide: %v", err)
	}
	if len(rr.Contents) == 0 || !strings.Contains(rr.Contents[0].Text, "panel_api_get") {
		t.Fatalf("unexpected guide resource: %+v", rr.Contents)
	}

	rr, err = cs.ReadResource(ctx, &sdk.ReadResourceParams{URI: "tervion://live/overview"})
	if err != nil {
		t.Fatalf("ReadResource live: %v", err)
	}
	if len(rr.Contents) == 0 || strings.Contains(rr.Contents[0].Text, "topsecret") || !strings.Contains(rr.Contents[0].Text, "nodes_dashboard") {
		t.Fatalf("unexpected live overview resource: %+v", rr.Contents)
	}
}
