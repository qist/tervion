package middleware

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/qist/sqlite"
	"gorm.io/gorm"

	"github.com/qist/tervion/internal/model/entity"
	apitoken "github.com/qist/tervion/internal/service/apitoken"
	"github.com/qist/tervion/internal/service/audit"
)

// 管理写操作审计：分类与动作名从路由模板推导，必须是可读的 `分类_动作`。
func TestAuditEventFor(t *testing.T) {
	cases := []struct {
		method string
		route  string
		cat    string
		event  string
	}{
		{http.MethodPost, "/api/v1/clients", "client", "client_create"},
		{http.MethodPut, "/api/v1/clients/:id", "client", "client_update"},
		{http.MethodDelete, "/api/v1/clients/:id", "client", "client_delete"},
		{http.MethodPost, "/api/v1/clients/:id/suspend", "client", "client_suspend"},
		{http.MethodPost, "/api/v1/clients/:id/reset-usage", "client", "client_reset_usage"},
		{http.MethodPost, "/api/v1/subscriptions/:id/rotate", "subscription", "subscription_rotate"},
		{http.MethodPost, "/api/v1/plan-templates", "plan", "plan_create"},
		{http.MethodDelete, "/api/v1/plan-variants/:id", "plan", "plan_delete"},
		{http.MethodPut, "/api/v1/system/settings", "system", "system_update"},
		{http.MethodPost, "/api/v1/backups/upload-restore", "system", "system_upload_restore"},
		{http.MethodDelete, "/api/v1/certificates/:id", "system", "system_delete"},
		{http.MethodPost, "/api/v1/users", "admin", "admin_create"},
		{http.MethodPost, "/api/v1/node-servers/:id/sync", "system", "system_sync"},
		{http.MethodPost, "/api/v1/runtime/apply", "system", "system_apply"},
		// 未知前缀 → admin 兜底
		{http.MethodPost, "/api/v1/whatever", "admin", "admin_create"},
	}
	for _, tc := range cases {
		cat, event := auditEventFor(tc.method, tc.route)
		if cat != tc.cat || event != tc.event {
			t.Errorf("%s %s => %s/%s, want %s/%s", tc.method, tc.route, cat, event, tc.cat, tc.event)
		}
	}
}

// 高频/认证/回调类路径不写安全审计；管理写面（含 node-servers/runtime）必须留痕。
func TestAuditWriteExempt(t *testing.T) {
	exempt := []string{
		"/api/v1/auth/login",
		"/api/v1/client-auth/login",
		"/api/v1/agent/report",
		"/api/v1/security/audit-events",
	}
	for _, route := range exempt {
		found := false
		for _, p := range auditWriteExemptPrefixes {
			if strings.HasPrefix(route, p) {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("%s 应被排除在管理写审计之外", route)
		}
	}
	// 正常业务写操作不能被误排除
	for _, route := range []string{
		"/api/v1/clients", "/api/v1/plan-templates", "/api/v1/backups/:id/restore",
		"/api/v1/node-servers/:id/sync", "/api/v1/runtime/apply",
	} {
		for _, p := range auditWriteExemptPrefixes {
			if strings.HasPrefix(route, p) {
				t.Errorf("%s 不应被排除（命中 %s）", route, p)
			}
		}
	}
}

func setupAuditTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Skipf("内存 SQLite 不可用（跳过）：%v", err)
	}
	// 审计写入在 goroutine 中异步执行：限制单连接，避免连接池开新连接得到空内存库。
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	sqlDB.SetMaxOpenConns(1)
	if err := db.AutoMigrate(&entity.SecurityAuditEvent{}, &entity.NodeAuditLog{}); err != nil {
		t.Fatal(err)
	}
	audit.Register(db)
	t.Cleanup(func() { audit.Register(nil) })
	return db
}

func waitAuditRows[T any](t *testing.T, db *gorm.DB, want int) []T {
	t.Helper()
	var rows []T
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		db.Find(&rows)
		if len(rows) >= want {
			return rows
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("审计写入超时：期望 >=%d 行，实际 %d 行", want, len(rows))
	return rows
}

// 管理写操作（含原豁免的 node-servers/runtime）必须把令牌 ID 落到顶层列，便于按令牌追责。
func TestAuditWritesRecordsAPITokenID(t *testing.T) {
	db := setupAuditTestDB(t)
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Set("user_id", int64(7))
		c.Set("api_token_id", int64(42))
		c.Set("mcp_operation_id", "client.suspend")
		c.Next()
	})
	r.Use(AuditWrites())
	paths := []string{
		"/api/v1/node-servers/1/sync",
		"/api/v1/runtime/apply",
		"/api/v1/clients/1/suspend",
	}
	r.POST("/api/v1/node-servers/:id/sync", func(c *gin.Context) { c.Status(http.StatusOK) })
	r.POST("/api/v1/runtime/apply", func(c *gin.Context) { c.Status(http.StatusOK) })
	r.POST("/api/v1/clients/:id/suspend", func(c *gin.Context) { c.Status(http.StatusOK) })
	for _, p := range paths {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodPost, p, nil))
		if w.Code != http.StatusOK {
			t.Fatalf("POST %s => %d", p, w.Code)
		}
	}
	events := waitAuditRows[entity.SecurityAuditEvent](t, db, len(paths))
	if len(events) != len(paths) {
		t.Fatalf("期望 %d 条审计事件，实际 %d 条", len(paths), len(events))
	}
	for _, ev := range events {
		if ev.APITokenID == nil || *ev.APITokenID != 42 {
			t.Errorf("event %s 缺少 api_token_id: %v", ev.EventType, ev.APITokenID)
		}
		if ev.MCPOperationID != "client.suspend" {
			t.Errorf("event %s 缺少 mcp_operation_id: %q", ev.EventType, ev.MCPOperationID)
		}
		var meta map[string]any
		if err := json.Unmarshal([]byte(ev.MetadataJSON), &meta); err != nil {
			t.Errorf("event %s metadata_json 解析失败: %v", ev.EventType, err)
			continue
		}
		if meta["auth_type"] != "api_token" || meta["api_token_id"] != float64(42) {
			t.Errorf("event %s metadata 缺少令牌归因: %v", ev.EventType, meta)
		}
		if meta["mcp_operation_id"] != "client.suspend" || meta["risk"] != "A" || meta["dry_run"] != false {
			t.Errorf("event %s metadata 缺少操作归因: %v", ev.EventType, meta)
		}
	}
}

// 只读令牌与 allowlist 拒绝的写请求必须留痕，并带上令牌/操作归因。
func TestDeniedScopedTokenWritesAuditedWithAttribution(t *testing.T) {
	db := setupAuditTestDB(t)
	gin.SetMode(gin.TestMode)
	old := apiTokenAuthenticator
	SetAPITokenAuthenticator(&stubAPITokenAuth{principals: map[string]*apitoken.Principal{
		"tv_read": {
			TokenID: 31, UserID: 7, Username: "ops", Role: "operator",
			Scope: apitoken.ScopeRead,
		},
		"tv_suspend": {
			TokenID: 32, UserID: 7, Username: "ops", Role: "operator",
			Scope: apitoken.ScopeWrite, OperationAllowlist: []string{"client.suspend"},
		},
	}})
	t.Cleanup(func() { SetAPITokenAuthenticator(old) })

	r := gin.New()
	r.Use(AuthRequired(), AuditWrites(), TokenOperationGuard())
	hits := 0
	handler := func(c *gin.Context) { hits++; c.Status(http.StatusOK) }
	r.POST("/api/v1/clients/:id/suspend", handler)
	r.POST("/api/v1/clients/:id/restore", handler)
	r.POST("/api/v1/clients/:id/reset-usage", handler)
	r.POST("/api/v1/clients/:id/renew", handler)

	cases := []struct {
		token, path, code string
	}{
		{"tv_read", "/api/v1/clients/5/suspend", "API_TOKEN_READ_ONLY"},
		{"tv_suspend", "/api/v1/clients/5/restore", "API_TOKEN_OPERATION_DENIED"},
		{"tv_suspend", "/api/v1/clients/5/reset-usage", "API_TOKEN_OPERATION_DENIED"},
		{"tv_suspend", "/api/v1/clients/5/renew", "API_TOKEN_OPERATION_DENIED"},
	}
	for _, tc := range cases {
		w := operationReq(r, http.MethodPost, tc.path, tc.token, "")
		if w.Code != http.StatusForbidden || errorCode(t, w) != tc.code {
			t.Fatalf("%s: want 403 %s, got %d %s", tc.path, tc.code, w.Code, w.Body.String())
		}
	}
	if hits != 0 {
		t.Fatalf("denied writes reached handler %d times", hits)
	}

	rows := waitAuditRows[entity.SecurityAuditEvent](t, db, len(cases))
	if len(rows) != len(cases) {
		t.Fatalf("期望 %d 条审计事件，实际 %d 条", len(cases), len(rows))
	}
	type want struct {
		tokenID int64
		opID    string
	}
	wants := map[string]want{
		"client_suspend":     {31, "client.suspend"},
		"client_restore":     {32, "client.restore"},
		"client_reset_usage": {32, "client.reset_usage"},
		"client_renew":       {32, ""},
	}
	for _, ev := range rows {
		w, ok := wants[ev.EventType]
		if !ok {
			t.Errorf("unexpected audit event_type %q", ev.EventType)
			continue
		}
		if ev.Result != "failure" || ev.APITokenID == nil || *ev.APITokenID != w.tokenID {
			t.Errorf("%s: result/token = %q/%v, want failure/%d", ev.EventType, ev.Result, ev.APITokenID, w.tokenID)
		}
		if ev.MCPOperationID != w.opID {
			t.Errorf("%s: mcp_operation_id = %q, want %q", ev.EventType, ev.MCPOperationID, w.opID)
		}
		var meta map[string]any
		if err := json.Unmarshal([]byte(ev.MetadataJSON), &meta); err != nil {
			t.Errorf("%s: metadata_json parse: %v", ev.EventType, err)
			continue
		}
		if meta["status"] != float64(http.StatusForbidden) || meta["api_token_id"] != float64(w.tokenID) {
			t.Errorf("%s: metadata status/token = %v/%v", ev.EventType, meta["status"], meta["api_token_id"])
		}
		if w.opID == "" {
			if _, exists := meta["mcp_operation_id"]; exists {
				t.Errorf("%s: unmatched write must not carry mcp_operation_id: %v", ev.EventType, meta)
			}
		} else if meta["mcp_operation_id"] != w.opID || meta["risk"] != "A" {
			t.Errorf("%s: metadata operation attribution = %v", ev.EventType, meta)
		}
	}
}

// 节点语义审计（node_audit_logs）同样要归因到具体 API 令牌。
func TestRecordNodeFromCtxRecordsAPITokenID(t *testing.T) {
	db := setupAuditTestDB(t)
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest(http.MethodPost, "/api/v1/node-servers/1/sync", nil)
	c.Set("user_id", int64(7))
	c.Set("api_token_id", int64(42))
	c.Set("mcp_operation_id", "node.sync")
	audit.RecordNodeFromCtx(c, 1, "sync_data", "", true, "")

	rows := waitAuditRows[entity.NodeAuditLog](t, db, 1)
	row := rows[0]
	if row.AdminID != 7 {
		t.Errorf("AdminID = %d, want 7", row.AdminID)
	}
	if row.APITokenID == nil || *row.APITokenID != 42 {
		t.Errorf("APITokenID = %v, want 42", row.APITokenID)
	}
	if row.MCPOperationID != "node.sync" {
		t.Errorf("MCPOperationID = %q, want node.sync", row.MCPOperationID)
	}
}
