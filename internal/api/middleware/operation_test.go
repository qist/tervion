package middleware

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/qist/tervion/internal/model/entity"
	"github.com/qist/tervion/internal/operation"
	"github.com/qist/tervion/internal/service/mcpapproval"
	"github.com/qist/tervion/internal/store/repository"
	apitoken "github.com/qist/tervion/internal/service/apitoken"
)

// operationProbeRouter wires the real AuthRequired + TokenOperationGuard chain
// with a stub API-token authenticator, recording every handler hit.
func operationProbeRouter(t *testing.T, principals map[string]*apitoken.Principal) (*gin.Engine, *[]string) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	old := apiTokenAuthenticator
	SetAPITokenAuthenticator(&stubAPITokenAuth{principals: principals})
	t.Cleanup(func() { SetAPITokenAuthenticator(old) })

	hits := &[]string{}
	mark := func(name string) gin.HandlerFunc {
		return func(c *gin.Context) {
			*hits = append(*hits, name)
			c.JSON(http.StatusOK, gin.H{
				"handler":         name,
				"mcp_operation":   c.GetString("mcp_operation_id"),
				"api_token_id":    c.GetInt64("api_token_id"),
				"api_token_scope": c.GetString("api_token_scope"),
			})
		}
	}

	r := gin.New()
	r.Use(AuthRequired(), TokenOperationGuard())
	r.POST("/api/v1/clients/:id/suspend", mark("suspend"))
	r.POST("/api/v1/clients/:id/restore", mark("restore"))
	r.POST("/api/v1/clients/:id/reset-usage", mark("reset-usage"))
	r.PUT("/api/v1/system/env-config", mark("env-config"))
	r.POST("/api/v1/auth/api-tokens", mark("api-tokens"))
	r.POST("/api/v1/auth/logout", mark("logout"))
	r.GET("/api/v1/clients/:id", mark("get-client"))
	return r, hits
}

func operationReq(r http.Handler, method, path, token, opHeader string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, nil)
	req.Header.Set("Authorization", "Bearer "+token)
	if opHeader != "" {
		req.Header.Set("X-Tervion-MCP-Operation-ID", opHeader)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func errorCode(t *testing.T, w *httptest.ResponseRecorder) string {
	t.Helper()
	var body struct {
		Code string `json:"code"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode error body: %v (%s)", err, w.Body.String())
	}
	return body.Code
}

func TestTokenOperationGuardAllowsListedAndAttributes(t *testing.T) {
	r, hits := operationProbeRouter(t, map[string]*apitoken.Principal{
		"tv_scoped": {
			TokenID: 11, UserID: 7, Username: "ops", Role: "operator",
			Scope: apitoken.ScopeWrite, OperationAllowlist: []string{"client.suspend", "client.restore"},
		},
	})

	// Listed write without header: allowed and attributed to the matched catalog op.
	w := operationReq(r, http.MethodPost, "/api/v1/clients/123/suspend", "tv_scoped", "")
	if w.Code != http.StatusOK {
		t.Fatalf("listed suspend: want 200, got %d: %s", w.Code, w.Body.String())
	}
	var okBody struct {
		Handler       string `json:"handler"`
		MCPOperation  string `json:"mcp_operation"`
		APITokenID    int64  `json:"api_token_id"`
		APITokenScope string `json:"api_token_scope"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &okBody); err != nil {
		t.Fatal(err)
	}
	if okBody.Handler != "suspend" || okBody.MCPOperation != "client.suspend" || okBody.APITokenID != 11 || okBody.APITokenScope != "write" {
		t.Fatalf("unexpected handler context: %+v", okBody)
	}

	// Listed write with matching header.
	w = operationReq(r, http.MethodPost, "/api/v1/clients/123/restore", "tv_scoped", "client.restore")
	if w.Code != http.StatusOK {
		t.Fatalf("listed restore with header: want 200, got %d: %s", w.Code, w.Body.String())
	}

	// Safe methods stay governed by scope only, even outside the write allowlist.
	w = operationReq(r, http.MethodGet, "/api/v1/clients/123", "tv_scoped", "")
	if w.Code != http.StatusOK {
		t.Fatalf("GET with scoped token: want 200, got %d: %s", w.Code, w.Body.String())
	}

	// Not in allowlist (even though it is a catalog A-grade op? reset-usage is C).
	w = operationReq(r, http.MethodPost, "/api/v1/clients/123/reset-usage", "tv_scoped", "")
	if w.Code != http.StatusForbidden || errorCode(t, w) != "API_TOKEN_OPERATION_DENIED" {
		t.Fatalf("unlisted write: want 403 API_TOKEN_OPERATION_DENIED, got %d %s", w.Code, w.Body.String())
	}

	// C-grade paths must never reach the handler.
	for _, tc := range []struct{ method, path string }{
		{http.MethodPut, "/api/v1/system/env-config"},
		{http.MethodPost, "/api/v1/auth/api-tokens"},
		{http.MethodPost, "/api/v1/auth/logout"},
	} {
		w = operationReq(r, tc.method, tc.path, "tv_scoped", "")
		if w.Code != http.StatusForbidden || errorCode(t, w) != "API_TOKEN_OPERATION_DENIED" {
			t.Errorf("%s %s: want 403 API_TOKEN_OPERATION_DENIED, got %d %s", tc.method, tc.path, w.Code, w.Body.String())
		}
	}

	// Header mismatch is rejected even for an allowed path.
	w = operationReq(r, http.MethodPost, "/api/v1/clients/123/suspend", "tv_scoped", "client.restore")
	if w.Code != http.StatusForbidden || errorCode(t, w) != "API_TOKEN_OPERATION_MISMATCH" {
		t.Fatalf("mismatched header: want 403 API_TOKEN_OPERATION_MISMATCH, got %d %s", w.Code, w.Body.String())
	}
	w = operationReq(r, http.MethodPost, "/api/v1/clients/123/suspend", "tv_scoped", "system.env_config")
	if w.Code != http.StatusForbidden || errorCode(t, w) != "API_TOKEN_OPERATION_MISMATCH" {
		t.Fatalf("forged header: want 403 API_TOKEN_OPERATION_MISMATCH, got %d %s", w.Code, w.Body.String())
	}

	// Only the successfully handled requests may have reached handlers.
	got := strings.Join(*hits, ",")
	want := "suspend,restore,get-client"
	if got != want {
		t.Fatalf("handler hits = %q, want %q", got, want)
	}
}

func TestTokenOperationGuardSubsetAllowlist(t *testing.T) {
	r, hits := operationProbeRouter(t, map[string]*apitoken.Principal{
		"tv_suspend_only": {
			TokenID: 12, UserID: 7, Username: "ops", Role: "operator",
			Scope: apitoken.ScopeWrite, OperationAllowlist: []string{"client.suspend"},
		},
	})

	if w := operationReq(r, http.MethodPost, "/api/v1/clients/5/suspend", "tv_suspend_only", "client.suspend"); w.Code != http.StatusOK {
		t.Fatalf("allowed suspend: want 200, got %d %s", w.Code, w.Body.String())
	}
	w := operationReq(r, http.MethodPost, "/api/v1/clients/5/restore", "tv_suspend_only", "")
	if w.Code != http.StatusForbidden || errorCode(t, w) != "API_TOKEN_OPERATION_DENIED" {
		t.Fatalf("restore not in allowlist: want 403 API_TOKEN_OPERATION_DENIED, got %d %s", w.Code, w.Body.String())
	}
	if len(*hits) != 1 || (*hits)[0] != "suspend" {
		t.Fatalf("handler hits = %v", *hits)
	}
}

func TestTokenOperationGuardEmptyAllowlistDeniesAllWrites(t *testing.T) {
	r, hits := operationProbeRouter(t, map[string]*apitoken.Principal{
		"tv_empty": {
			TokenID: 13, UserID: 7, Username: "ops", Role: "admin",
			Scope: apitoken.ScopeWrite,
		},
	})

	// An empty allowlist without unrestricted_writes is fail-closed: every
	// write, including catalog A-grade ops and non-catalog writes, is denied.
	for _, tc := range []struct{ method, path string }{
		{http.MethodPost, "/api/v1/clients/1/suspend"},
		{http.MethodPost, "/api/v1/clients/1/restore"},
		{http.MethodPost, "/api/v1/clients/1/reset-usage"},
		{http.MethodPut, "/api/v1/system/env-config"},
		{http.MethodPost, "/api/v1/auth/api-tokens"},
		{http.MethodPost, "/api/v1/auth/logout"},
	} {
		w := operationReq(r, tc.method, tc.path, "tv_empty", "")
		if w.Code != http.StatusForbidden || errorCode(t, w) != "API_TOKEN_OPERATION_DENIED" {
			t.Errorf("%s %s with empty allowlist: want 403 API_TOKEN_OPERATION_DENIED, got %d %s", tc.method, tc.path, w.Code, w.Body.String())
		}
	}

	// Safe methods remain governed by the read/write scope and still pass.
	w := operationReq(r, http.MethodGet, "/api/v1/clients/123", "tv_empty", "")
	if w.Code != http.StatusOK {
		t.Fatalf("GET with empty-allowlist write token: want 200, got %d %s", w.Code, w.Body.String())
	}
	if got := strings.Join(*hits, ","); got != "get-client" {
		t.Fatalf("handler hits = %q, want only get-client", got)
	}
}

func TestTokenOperationGuardUnrestrictedWritesOptIn(t *testing.T) {
	r, hits := operationProbeRouter(t, map[string]*apitoken.Principal{
		"tv_unrestricted": {
			TokenID: 15, UserID: 7, Username: "ops", Role: "admin",
			Scope: apitoken.ScopeWrite, UnrestrictedWrites: true,
		},
	})

	// Explicit opt-in allows all writes (legacy behavior), still subject to RBAC.
	cases := []struct {
		method, path, header, wantHandler string
	}{
		{http.MethodPost, "/api/v1/clients/1/suspend", "client.suspend", "suspend"},
		{http.MethodPost, "/api/v1/clients/1/restore", "", "restore"},
		{http.MethodPost, "/api/v1/clients/1/reset-usage", "", "reset-usage"},
		{http.MethodPut, "/api/v1/system/env-config", "", "env-config"},
		{http.MethodPost, "/api/v1/auth/api-tokens", "", "api-tokens"},
		{http.MethodPost, "/api/v1/auth/logout", "", "logout"},
	}
	for _, tc := range cases {
		w := operationReq(r, tc.method, tc.path, "tv_unrestricted", tc.header)
		if w.Code != http.StatusOK {
			t.Errorf("%s %s with unrestricted_writes: want 200, got %d %s", tc.method, tc.path, w.Code, w.Body.String())
			continue
		}
		var body struct {
			Handler      string `json:"handler"`
			MCPOperation string `json:"mcp_operation"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
			t.Fatal(err)
		}
		if body.Handler != tc.wantHandler {
			t.Errorf("%s %s handler = %q, want %q", tc.method, tc.path, body.Handler, tc.wantHandler)
		}
		if tc.wantHandler == "suspend" && body.MCPOperation != "client.suspend" {
			t.Errorf("matched write should still be attributed, got %q", body.MCPOperation)
		}
	}

	// A mismatched attribution header is still rejected for a matched op.
	w := operationReq(r, http.MethodPost, "/api/v1/clients/1/suspend", "tv_unrestricted", "client.restore")
	if w.Code != http.StatusForbidden || errorCode(t, w) != "API_TOKEN_OPERATION_MISMATCH" {
		t.Fatalf("mismatched header with unrestricted_writes: want 403 API_TOKEN_OPERATION_MISMATCH, got %d %s", w.Code, w.Body.String())
	}
	if len(*hits) != len(cases) {
		t.Fatalf("handler hits = %v, want %d successful writes only", *hits, len(cases))
	}
}

func TestTokenOperationGuardIgnoresNonAPITokenRequests(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(TokenOperationGuard())
	r.POST("/api/v1/system/env-config", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"mcp_operation": c.GetString("mcp_operation_id")})
	})
	w := operationReq(r, http.MethodPost, "/api/v1/system/env-config", "", "")
	if w.Code != http.StatusOK {
		t.Fatalf("request without API token context must pass guard, got %d: %s", w.Code, w.Body.String())
	}
}

func TestTokenOperationGuardReadTokenStillBlockedByAuth(t *testing.T) {
	r, hits := operationProbeRouter(t, map[string]*apitoken.Principal{
		"tv_read": {
			TokenID: 14, UserID: 7, Username: "ops", Role: "operator",
			Scope: apitoken.ScopeRead,
		},
	})
	w := operationReq(r, http.MethodPost, "/api/v1/clients/1/suspend", "tv_read", "")
	if w.Code != http.StatusForbidden || errorCode(t, w) != "API_TOKEN_READ_ONLY" {
		t.Fatalf("read token POST: want 403 API_TOKEN_READ_ONLY, got %d %s", w.Code, w.Body.String())
	}
	if len(*hits) != 0 {
		t.Fatalf("read token write reached handler: %v", *hits)
	}
}

func TestTokenOperationGuardAttributesDeniedMatchedOperation(t *testing.T) {
	gin.SetMode(gin.TestMode)
	old := apiTokenAuthenticator
	SetAPITokenAuthenticator(&stubAPITokenAuth{principals: map[string]*apitoken.Principal{
		"tv_suspend": {
			TokenID: 21, UserID: 7, Username: "ops", Role: "operator",
			Scope: apitoken.ScopeWrite, OperationAllowlist: []string{"client.suspend"},
		},
		"tv_empty": {
			TokenID: 22, UserID: 7, Username: "ops", Role: "operator",
			Scope: apitoken.ScopeWrite,
		},
	}})
	t.Cleanup(func() { SetAPITokenAuthenticator(old) })

	var seen []string
	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Next()
		seen = append(seen, c.GetString("mcp_operation_id"))
	})
	r.Use(AuthRequired(), TokenOperationGuard())
	hits := 0
	handler := func(c *gin.Context) { hits++; c.Status(http.StatusOK) }
	r.POST("/api/v1/clients/:id/restore", handler)
	r.POST("/api/v1/clients/:id/renew", handler)

	// Matched A-grade write denied by allowlist still carries its catalog op ID.
	w := operationReq(r, http.MethodPost, "/api/v1/clients/5/restore", "tv_suspend", "")
	if w.Code != http.StatusForbidden || errorCode(t, w) != "API_TOKEN_OPERATION_DENIED" {
		t.Fatalf("restore: want 403 API_TOKEN_OPERATION_DENIED, got %d %s", w.Code, w.Body.String())
	}
	// Empty allowlist (fail-closed) denial is attributed the same way.
	w = operationReq(r, http.MethodPost, "/api/v1/clients/5/restore", "tv_empty", "")
	if w.Code != http.StatusForbidden || errorCode(t, w) != "API_TOKEN_OPERATION_DENIED" {
		t.Fatalf("empty allowlist restore: want 403 API_TOKEN_OPERATION_DENIED, got %d %s", w.Code, w.Body.String())
	}
	// Unmatched C-grade write must not get any operation attribution.
	w = operationReq(r, http.MethodPost, "/api/v1/clients/5/renew", "tv_suspend", "")
	if w.Code != http.StatusForbidden || errorCode(t, w) != "API_TOKEN_OPERATION_DENIED" {
		t.Fatalf("renew: want 403 API_TOKEN_OPERATION_DENIED, got %d %s", w.Code, w.Body.String())
	}
	if len(seen) != 3 || seen[0] != "client.restore" || seen[1] != "client.restore" || seen[2] != "" {
		t.Fatalf("denied operation attribution = %q, want [client.restore client.restore \"\"]", seen)
	}
	if hits != 0 {
		t.Fatalf("denied writes reached handler %d times", hits)
	}
}

// TestTokenOperationGuardRequiresBGradeApproval 验证 B 级写操作的带外审批强制：
// 无码/坏码/重放/摘要不符全部 403 fail-closed；有效码放行、一次性消费、
// 审批绑定 digest（body 变动即失效）；body 在守卫读取后必须对 handler 可用。
func TestTokenOperationGuardRequiresBGradeApproval(t *testing.T) {
	db := setupAuditTestDB(t)
	if err := db.AutoMigrate(&entity.MCPChangeApproval{}); err != nil {
		t.Fatal(err)
	}
	svc := mcpapproval.NewService(repository.NewMCPChangeApprovalRepository(db))
	oldValidator := mcpApprovalValidator
	SetMCPApprovalValidator(svc.Validate)
	t.Cleanup(func() { SetMCPApprovalValidator(oldValidator) })

	gin.SetMode(gin.TestMode)
	old := apiTokenAuthenticator
	SetAPITokenAuthenticator(&stubAPITokenAuth{principals: map[string]*apitoken.Principal{
		"tv_b": {
			TokenID: 51, UserID: 7, Username: "ops", Role: "admin",
			Scope: apitoken.ScopeWrite, OperationAllowlist: []string{"system.maintenance.set"},
		},
		"tv_unrestricted": {
			TokenID: 52, UserID: 7, Username: "ops", Role: "admin",
			Scope: apitoken.ScopeWrite, UnrestrictedWrites: true,
		},
	}})
	t.Cleanup(func() { SetAPITokenAuthenticator(old) })

	ctx := context.Background()
	const bodyOn = `{"enabled":true,"message":"mcp"}`
	digestOn := operation.RequestDigest(mustOp(t, "system.maintenance.set"), "/api/v1/system/maintenance", bodyOn, 0)
	created, err := svc.Create(ctx, 2, mcpapproval.CreateInput{Operation: "system.maintenance.set", TargetID: 0, Digest: digestOn, TTLMinutes: 5})
	if err != nil {
		t.Fatalf("create approval: %v", err)
	}
	code := created.Plaintext

	var seenEnabled bool
	var seenMessage string
	r := gin.New()
	r.Use(AuthRequired(), TokenOperationGuard())
	r.PUT("/api/v1/system/maintenance", func(c *gin.Context) {
		var body struct {
			Enabled bool   `json:"enabled"`
			Message string `json:"message"`
		}
		if err := c.ShouldBindJSON(&body); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"code": "BIND_FAILED"})
			return
		}
		seenEnabled = body.Enabled
		seenMessage = body.Message
		c.Status(http.StatusOK)
	})

	reqWithCode := func(token, body, approval string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPut, "/api/v1/system/maintenance", strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Content-Type", "application/json")
		if approval != "" {
			req.Header.Set("X-Tervion-MCP-Approval-Code", approval)
		}
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		return w
	}

	// 无审批码 → 403 REQUIRED，handler 不执行。
	w := reqWithCode("tv_b", bodyOn, "")
	if w.Code != http.StatusForbidden || errorCode(t, w) != "API_TOKEN_APPROVAL_REQUIRED" {
		t.Fatalf("missing approval: want 403 REQUIRED, got %d %s", w.Code, w.Body.String())
	}
	// 坏码 → INVALID。
	w = reqWithCode("tv_b", bodyOn, "tva_0000000000000000000000000000000000000000000000000000000000000000")
	if w.Code != http.StatusForbidden || errorCode(t, w) != "API_TOKEN_APPROVAL_INVALID" {
		t.Fatalf("bad approval: want 403 INVALID, got %d %s", w.Code, w.Body.String())
	}
	// 绑定其它 digest 的码 → DIGEST_MISMATCH。
	createdOff, _ := svc.Create(ctx, 2, mcpapproval.CreateInput{Operation: "system.maintenance.set", TargetID: 0,
		Digest: operation.RequestDigest(mustOp(t, "system.maintenance.set"), "/api/v1/system/maintenance", `{"enabled":false}`, 0), TTLMinutes: 5})
	w = reqWithCode("tv_b", bodyOn, createdOff.Plaintext)
	if w.Code != http.StatusForbidden || errorCode(t, w) != "API_TOKEN_APPROVAL_DIGEST_MISMATCH" {
		t.Fatalf("mismatched approval: want 403 DIGEST_MISMATCH, got %d %s", w.Code, w.Body.String())
	}
	// unrestricted 令牌同样被强制审批。
	w = reqWithCode("tv_unrestricted", bodyOn, "")
	if w.Code != http.StatusForbidden || errorCode(t, w) != "API_TOKEN_APPROVAL_REQUIRED" {
		t.Fatalf("unrestricted without approval: want 403 REQUIRED, got %d %s", w.Code, w.Body.String())
	}
	// 有效码 → 200，body 已还原给 handler，审批一次性消费。
	w = reqWithCode("tv_b", bodyOn, code)
	if w.Code != http.StatusOK {
		t.Fatalf("valid approval: want 200, got %d %s", w.Code, w.Body.String())
	}
	if !seenEnabled || seenMessage != "mcp" {
		t.Fatalf("handler body not restored: enabled=%v message=%q", seenEnabled, seenMessage)
	}
	// 重放同一码 → USED。
	w = reqWithCode("tv_b", bodyOn, code)
	if w.Code != http.StatusForbidden || errorCode(t, w) != "API_TOKEN_APPROVAL_USED" {
		t.Fatalf("replay: want 403 USED, got %d %s", w.Code, w.Body.String())
	}

	// 审计：成功的 B 级写带 mcp_approval_id + risk=B；被拒写同样归因。
	r2 := gin.New()
	r2.Use(AuthRequired(), AuditWrites(), TokenOperationGuard())
	r2.PUT("/api/v1/system/maintenance", func(c *gin.Context) { c.Status(http.StatusOK) })
	created2, _ := svc.Create(ctx, 2, mcpapproval.CreateInput{Operation: "system.maintenance.set", TargetID: 0, Digest: digestOn, TTLMinutes: 5})
	req := httptest.NewRequest(http.MethodPut, "/api/v1/system/maintenance", strings.NewReader(bodyOn))
	req.Header.Set("Authorization", "Bearer tv_b")
	req.Header.Set("X-Tervion-MCP-Approval-Code", created2.Plaintext)
	w2 := httptest.NewRecorder()
	r2.ServeHTTP(w2, req)
	if w2.Code != http.StatusOK {
		t.Fatalf("audit path write: want 200, got %d %s", w2.Code, w2.Body.String())
	}
	rows := waitAuditRows[entity.SecurityAuditEvent](t, db, 1)
	meta := map[string]any{}
	if err := json.Unmarshal([]byte(rows[0].MetadataJSON), &meta); err != nil {
		t.Fatalf("metadata parse: %v", err)
	}
	if meta["risk"] != "B" || meta["mcp_approval_id"] == nil {
		t.Fatalf("audit metadata missing approval attribution: %v", meta)
	}
}

func mustOp(t *testing.T, id string) operation.Operation {
	t.Helper()
	op, ok := operation.ByID(id)
	if !ok {
		t.Fatalf("operation %q missing from catalog", id)
	}
	return op
}
