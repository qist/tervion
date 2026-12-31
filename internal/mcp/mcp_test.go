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
		"recovery_codes", "cookie", "key", "access_key", "client_key", "signing_key",
		"mac_key", "eab_mac_key", "b64MacKey", "secretKey", "apiKey", "key_pem",
		"credentials_enc", "credential", "signature", "passphrase",
	}
	for _, k := range sensitive {
		if !isSensitiveKey(k) {
			t.Errorf("key %q should be sensitive", k)
		}
	}
	safe := []string{
		"id", "name", "token_masked", "token_prefix", "totp_enabled", "secret_configured",
		"key_type", "public_key", "public_key_sha256", "public_keys", "key_bits", "key_id",
		"key_path", "key_algorithm", "signature_algorithm", "cert_content", "status",
		"dsn_status", "user_id", "",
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
				"signature": "sig-value", "access_key": "ak-value", "key": "raw-key",
				"credentials_enc": "enc-value", "b64MacKey": "mac-value",
				"public_key": "pub-key", "key_type": "ecdsa", "key_bits": float64(256),
				"nested": map[string]any{"private_key": "pem-value", "name": "x"},
			},
		},
		"password": "",
		"endpoint": "postgres://admin:s3cr3t@db.example:5432/tervion",
		"callback": "https://panel.example/cb?token=querysecret&ok=1",
		"remark":   "connect with password=hunter2 and Authorization: Bearer jwttoken123",
		"note":     "plain unit",
	}
	out := redactValue(in).(map[string]any)

	item := out["items"].([]any)[0].(map[string]any)
	if item["token"] != "[REDACTED]" {
		t.Fatalf("token not redacted: %v", item["token"])
	}
	if item["token_masked"] != "tv_***" {
		t.Fatalf("non-secret metadata should be preserved: %v", item["token_masked"])
	}
	for _, k := range []string{"signature", "access_key", "key", "credentials_enc", "b64MacKey"} {
		if item[k] != "[REDACTED]" {
			t.Errorf("sensitive field %q not redacted: %v", k, item[k])
		}
	}
	if item["public_key"] != "pub-key" || item["key_type"] != "ecdsa" || item["key_bits"] != float64(256) {
		t.Errorf("public key metadata should be preserved: %+v", item)
	}
	nested := item["nested"].(map[string]any)
	if nested["private_key"] != "[REDACTED]" || nested["name"] != "x" {
		t.Fatalf("nested redaction mismatch: %+v", nested)
	}
	if out["password"] != "" {
		t.Fatalf("empty secret should stay empty: %v", out["password"])
	}
	endpoint := out["endpoint"].(string)
	if strings.Contains(endpoint, "s3cr3t") || strings.Contains(endpoint, "admin:") || !strings.Contains(endpoint, "[REDACTED]@db.example") {
		t.Fatalf("URL userinfo not redacted: %q", endpoint)
	}
	callback := out["callback"].(string)
	if strings.Contains(callback, "querysecret") || !strings.Contains(callback, "token=[REDACTED]") || !strings.Contains(callback, "ok=1") {
		t.Fatalf("URL secret query parameter not redacted: %q", callback)
	}
	remark := out["remark"].(string)
	if strings.Contains(remark, "hunter2") || strings.Contains(remark, "jwttoken123") || strings.Count(remark, "[REDACTED]") != 2 {
		t.Fatalf("free-form credentials not redacted: %q", remark)
	}
	if out["note"] != "plain unit" {
		t.Fatalf("ordinary text should be unchanged: %v", out["note"])
	}
	if in["items"].([]any)[0].(map[string]any)["token"] != "abc" || in["endpoint"] != "postgres://admin:s3cr3t@db.example:5432/tervion" {
		t.Fatalf("redactValue must not mutate the input map")
	}
}

func TestClientNonJSONRedaction(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/text"):
			_, _ = io.WriteString(w, "plain body postgres://admin:s3cr3t@db.example/app password=hunter2 Authorization: Bearer jwttoken123")
		default:
			http.Error(w, "upstream failed https://ops:topsecret@panel.example/hook?token=leakme", http.StatusBadGateway)
		}
	}))
	defer srv.Close()
	c := NewClient(srv.URL, "tv_test", false)

	res, err := c.Do(context.Background(), http.MethodGet, "/api/v1/text", nil, nil)
	if err != nil {
		t.Fatalf("non-JSON success: %v", err)
	}
	text := res.(map[string]any)["text"].(string)
	for _, leak := range []string{"s3cr3t", "hunter2", "jwttoken123", "admin:"} {
		if strings.Contains(text, leak) {
			t.Fatalf("non-JSON response leaked %q: %s", leak, text)
		}
	}
	if !strings.Contains(text, "[REDACTED]") {
		t.Fatalf("non-JSON response should contain redaction marker: %s", text)
	}

	_, err = c.Do(context.Background(), http.MethodGet, "/api/v1/fail", nil, nil)
	if err == nil {
		t.Fatal("non-JSON error response should fail")
	}
	msg := err.Error()
	for _, leak := range []string{"topsecret", "leakme", "ops:"} {
		if strings.Contains(msg, leak) {
			t.Fatalf("non-JSON error leaked %q: %s", leak, msg)
		}
	}
	if !strings.Contains(msg, "502") || !strings.Contains(msg, "[REDACTED]") {
		t.Fatalf("non-JSON error should include status and redaction marker: %s", msg)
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
		{"/node-servers/1/%73hare-links", "", true},
		{"/node-servers/1/share%2dlinks", "", true},
		{"/api/v1/clients/1%2f..%2fsystem", "", true},
		{"/api/v1/clients\\..\\system", "", true},
		{"/clients/\x00", "", true},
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
		// Percent-encoded variants must be rejected rather than decoded.
		"/api/v1/node-servers/1/%73hare-links",
		"/api/v1/system/%65nv-config",
		"/api/v1/node-servers/1/install%2Dscript",
		"/api/v1/node-servers/1/share%5flinks",
	}
	for _, p := range blocked {
		if err := validateReadPath(p); err == nil {
			t.Errorf("path %q should be blocked", p)
		}
	}
}

type fakePanel struct {
	mu               sync.Mutex
	calls            []string
	writeHeaders     []string
	lastWriteBody    string
	lastApprovalCode string
	clientStatus     string
	maintenanceOn    bool
	ts               *httptest.Server
}

func newFakePanel(t *testing.T) *fakePanel {
	t.Helper()
	fp := &fakePanel{clientStatus: "active"}
	fp.ts = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fp.mu.Lock()
		fp.calls = append(fp.calls, r.Method+" "+r.URL.RequestURI())
		if r.Method != http.MethodGet {
			fp.writeHeaders = append(fp.writeHeaders, r.Method+" "+r.URL.Path+" op="+r.Header.Get("X-Tervion-MCP-Operation-ID"))
			raw, _ := io.ReadAll(io.LimitReader(r.Body, 1<<20))
			fp.lastWriteBody = string(raw)
			fp.lastApprovalCode = r.Header.Get("X-Tervion-MCP-Approval-Code")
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
			if r.Method == http.MethodGet {
				fp.mu.Lock()
				status := fp.clientStatus
				fp.mu.Unlock()
				_, _ = fmt.Fprintf(w, `{"data":{"id":123,"email":"test@example.com","status":%q,"password":"leak"}}`, status)
				return
			}
			if r.Method != http.MethodPut {
				w.WriteHeader(http.StatusNotFound)
				_, _ = io.WriteString(w, `{"code":"NOT_FOUND","message":"not found"}`)
				return
			}
			fp.mu.Lock()
			fp.clientStatus = "updated"
			fp.mu.Unlock()
			_, _ = io.WriteString(w, `{"data":{"id":123,"email":"test@example.com","status":"active","quota_bytes":107374182400}}`)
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
		case "/api/v1/clients/123/reset-usage":
			if r.Method != http.MethodPost {
				w.WriteHeader(http.StatusNotFound)
				_, _ = io.WriteString(w, `{"code":"NOT_FOUND","message":"not found"}`)
				return
			}
			_, _ = io.WriteString(w, `{"data":{"message":"usage reset"}}`)
		case "/api/v1/plan-templates":
			if r.Method != http.MethodPost {
				w.WriteHeader(http.StatusNotFound)
				_, _ = io.WriteString(w, `{"code":"NOT_FOUND","message":"not found"}`)
				return
			}
			_, _ = io.WriteString(w, `{"data":{"id":55,"name":"starter","enabled":true}}`)
		case "/api/v1/plan-templates/55":
			if r.Method == http.MethodGet {
				_, _ = io.WriteString(w, `{"data":{"id":55,"name":"starter","enabled":true}}`)
				return
			}
			if r.Method != http.MethodPut {
				w.WriteHeader(http.StatusNotFound)
				_, _ = io.WriteString(w, `{"code":"NOT_FOUND","message":"not found"}`)
				return
			}
			_, _ = io.WriteString(w, `{"data":{"id":55,"name":"starter","enabled":false}}`)
		case "/api/v1/traffic-packs":
			if r.Method != http.MethodPost {
				w.WriteHeader(http.StatusNotFound)
				_, _ = io.WriteString(w, `{"code":"NOT_FOUND","message":"not found"}`)
				return
			}
			_, _ = io.WriteString(w, `{"data":{"id":9,"name":"topup-100g","quota_bytes":107374182400}}`)
		case "/api/v1/traffic-packs/9":
			if r.Method == http.MethodGet {
				_, _ = io.WriteString(w, `{"data":{"id":9,"name":"topup-100g","quota_bytes":107374182400}}`)
				return
			}
			if r.Method != http.MethodPut {
				w.WriteHeader(http.StatusNotFound)
				_, _ = io.WriteString(w, `{"code":"NOT_FOUND","message":"not found"}`)
				return
			}
			_, _ = io.WriteString(w, `{"data":{"id":9,"name":"topup-100g","quota_bytes":214748364800}}`)
		case "/api/v1/tickets/77":
			if r.Method != http.MethodGet {
				w.WriteHeader(http.StatusNotFound)
				_, _ = io.WriteString(w, `{"code":"NOT_FOUND","message":"not found"}`)
				return
			}
			_, _ = io.WriteString(w, `{"data":{"ticket":{"id":77,"status":"open","title":"cannot connect"},"messages":[]}}`)
		case "/api/v1/tickets/77/reply":
			if r.Method != http.MethodPost {
				w.WriteHeader(http.StatusNotFound)
				_, _ = io.WriteString(w, `{"code":"NOT_FOUND","message":"not found"}`)
				return
			}
			_, _ = io.WriteString(w, `{"data":{"message":"replied"}}`)
		case "/api/v1/tickets/77/close":
			if r.Method != http.MethodPost {
				w.WriteHeader(http.StatusNotFound)
				_, _ = io.WriteString(w, `{"code":"NOT_FOUND","message":"not found"}`)
				return
			}
			_, _ = io.WriteString(w, `{"data":{"message":"closed"}}`)
		case "/api/v1/system/maintenance":
			if r.Method == http.MethodGet {
				_, _ = fmt.Fprintf(w, `{"data":{"enabled":%v,"message":""}}`, fp.maintenanceOn)
				return
			}
			if r.Method != http.MethodPut {
				w.WriteHeader(http.StatusNotFound)
				_, _ = io.WriteString(w, `{"code":"NOT_FOUND","message":"not found"}`)
				return
			}
			var body struct {
				Enabled bool `json:"enabled"`
			}
			fp.mu.Lock()
			_ = json.Unmarshal([]byte(fp.lastWriteBody), &body)
			fp.maintenanceOn = body.Enabled
			fp.mu.Unlock()
			_, _ = fmt.Fprintf(w, `{"data":{"message":"maintenance updated"}}`)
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

func (fp *fakePanel) lastWriteBodyJSON() string {
	fp.mu.Lock()
	defer fp.mu.Unlock()
	return fp.lastWriteBody
}

func (fp *fakePanel) lastApprovalHeader() string {
	fp.mu.Lock()
	defer fp.mu.Unlock()
	return fp.lastApprovalCode
}

func (fp *fakePanel) maintenanceState() bool {
	fp.mu.Lock()
	defer fp.mu.Unlock()
	return fp.maintenanceOn
}

func (fp *fakePanel) currentClientStatus() string {
	fp.mu.Lock()
	defer fp.mu.Unlock()
	return fp.clientStatus
}

func newTestSession(t *testing.T, fp *fakePanel) *sdk.ClientSession {
	t.Helper()
	return newTestSessionWithClientOptions(t, fp, nil, nil)
}

// newTestSessionWithElicitation connects a client whose ElicitationHandler is
// handler (which also makes the client advertise elicitation capability). An
// empty protocolVersion uses the SDK default (newest protocol, MRTR flow).
func newTestSessionWithElicitation(t *testing.T, fp *fakePanel, handler func(context.Context, *sdk.ElicitRequest) (*sdk.ElicitResult, error), protocolVersion string) *sdk.ClientSession {
	t.Helper()
	opts := &sdk.ClientOptions{ElicitationHandler: handler}
	var sopts *sdk.ClientSessionOptions
	if protocolVersion != "" {
		sopts = &sdk.ClientSessionOptions{ProtocolVersion: protocolVersion}
	}
	return newTestSessionWithClientOptions(t, fp, opts, sopts)
}

func newTestSessionWithClientOptions(t *testing.T, fp *fakePanel, copts *sdk.ClientOptions, sopts *sdk.ClientSessionOptions) *sdk.ClientSession {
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
	cli := sdk.NewClient(&sdk.Implementation{Name: "test-client", Version: "1.0"}, copts)
	cs, err := cli.Connect(ctx, clientTransport, sopts)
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
			if tool.Annotations.DestructiveHint == nil {
				t.Errorf("write tool %q must declare destructiveHint", tool.Name)
			} else if tool.Name == "confirm_change" && !*tool.Annotations.DestructiveHint {
				t.Errorf("confirm_change must be marked destructive: it commits state-changing writes")
			} else if tool.Name == "plan_change" && *tool.Annotations.DestructiveHint {
				t.Errorf("plan_change only reads state and should not be marked destructive")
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
