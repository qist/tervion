package apitoken

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/qist/sqlite"
	"gorm.io/gorm"

	"github.com/qist/tervion/internal/model/entity"
	apitokensvc "github.com/qist/tervion/internal/service/apitoken"
	"github.com/qist/tervion/internal/store/repository"
)

func newTestEnv(t *testing.T) (*gin.Engine, *gorm.DB, *apitokensvc.Service) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	gdb, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Skipf("内存 SQLite 不可用（跳过）：%v", err)
	}
	if err := gdb.AutoMigrate(&entity.User{}, &entity.APIToken{}); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	now := time.Now()
	users := []entity.User{
		{ID: 1, Username: "admin", PasswordHash: "x", Role: "admin", Status: 1, CreatedAt: now, UpdatedAt: now},
		{ID: 2, Username: "viewer", PasswordHash: "x", Role: "viewer", Status: 1, CreatedAt: now, UpdatedAt: now},
	}
	if err := gdb.Create(&users).Error; err != nil {
		t.Fatal(err)
	}
	svc := apitokensvc.NewService(repository.NewAPITokenRepository(gdb))
	h := NewHandler(svc)

	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Set("user_id", int64(1))
		c.Set("username", "admin")
		role := c.GetHeader("X-Test-Role")
		if role == "" {
			role = "admin"
		}
		c.Set("role", role)
		c.Next()
	})
	r.GET("/api-tokens", h.List)
	r.POST("/api-tokens", h.Create)
	r.DELETE("/api-tokens/:id", h.Revoke)
	return r, gdb, svc
}

func doJSON(r http.Handler, method, path, body, role string) *httptest.ResponseRecorder {
	var rdr *bytes.Reader
	if body != "" {
		rdr = bytes.NewReader([]byte(body))
	} else {
		rdr = bytes.NewReader(nil)
	}
	req := httptest.NewRequest(method, path, rdr)
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if role != "" {
		req.Header.Set("X-Test-Role", role)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestCreateListRevokeFlow(t *testing.T) {
	r, gdb, svc := newTestEnv(t)

	w := doJSON(r, http.MethodPost, "/api-tokens", `{"name":"ai","role":"viewer","scope":"read"}`, "admin")
	if w.Code != http.StatusCreated {
		t.Fatalf("create: want 201, got %d: %s", w.Code, w.Body.String())
	}
	var created struct {
		Data struct {
			Plaintext string `json:"plaintext"`
			Warning   string `json:"warning"`
			Token     struct {
				ID          int64  `json:"id"`
				Name        string `json:"name"`
				Role        string `json:"role"`
				Scope       string `json:"scope"`
				TokenPrefix string `json:"token_prefix"`
			} `json:"token"`
		} `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &created); err != nil {
		t.Fatalf("decode create: %v", err)
	}
	if !strings.HasPrefix(created.Data.Plaintext, apitokensvc.TokenPrefix) {
		t.Fatalf("plaintext token missing prefix: %q", created.Data.Plaintext)
	}
	if created.Data.Token.Name != "ai" || created.Data.Token.Role != "viewer" || created.Data.Token.Scope != "read" {
		t.Fatalf("unexpected token response: %+v", created.Data.Token)
	}
	if created.Data.Warning == "" {
		t.Fatalf("create response should warn that plaintext is shown once")
	}
	if strings.Contains(w.Body.String(), "token_hash") {
		t.Fatalf("create response must not expose token_hash")
	}

	var row entity.APIToken
	if err := gdb.First(&row, created.Data.Token.ID).Error; err != nil {
		t.Fatal(err)
	}
	if row.TokenHash == created.Data.Plaintext {
		t.Fatalf("database stored plaintext token instead of a hash")
	}

	w = doJSON(r, http.MethodGet, "/api-tokens", "", "viewer")
	if w.Code != http.StatusOK {
		t.Fatalf("list: want 200, got %d: %s", w.Code, w.Body.String())
	}
	if strings.Contains(w.Body.String(), "token_hash") || strings.Contains(w.Body.String(), row.TokenHash) {
		t.Fatalf("list response must not leak token hash")
	}
	var listed struct {
		Data struct {
			Items []map[string]any `json:"items"`
			Total int              `json:"total"`
		} `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &listed); err != nil {
		t.Fatal(err)
	}
	if listed.Data.Total != 1 || len(listed.Data.Items) != 1 {
		t.Fatalf("unexpected list: %+v", listed.Data)
	}

	w = doJSON(r, http.MethodDelete, "/api-tokens/"+strconv.FormatInt(created.Data.Token.ID, 10), "", "admin")
	if w.Code != http.StatusOK {
		t.Fatalf("revoke: want 200, got %d: %s", w.Code, w.Body.String())
	}
	if _, err := svc.Authenticate(context.Background(), created.Data.Plaintext); !errors.Is(err, apitokensvc.ErrRevoked) {
		t.Fatalf("token should be revoked after DELETE, got %v", err)
	}
}

func TestCreateRejectsRoleEscalationAndCrossUserRevoke(t *testing.T) {
	r, gdb, _ := newTestEnv(t)

	w := doJSON(r, http.MethodPost, "/api-tokens", `{"name":"bad","role":"admin"}`, "viewer")
	if w.Code != http.StatusForbidden {
		t.Fatalf("viewer creating admin token: want 403, got %d: %s", w.Code, w.Body.String())
	}

	w = doJSON(r, http.MethodPost, "/api-tokens", `{"name":"bad","scope":"everything"}`, "admin")
	if w.Code != http.StatusBadRequest {
		t.Fatalf("invalid scope: want 400, got %d: %s", w.Code, w.Body.String())
	}

	other := entity.APIToken{
		UserID: 2, Name: "other", TokenHash: strings.Repeat("a", 64),
		TokenPrefix: "tv_aaaaaaaa", Role: "viewer", Scope: "read",
		CreatedAt: time.Now(), UpdatedAt: time.Now(),
	}
	if err := gdb.Create(&other).Error; err != nil {
		t.Fatal(err)
	}
	w = doJSON(r, http.MethodDelete, "/api-tokens/"+strconv.FormatInt(other.ID, 10), "", "admin")
	if w.Code != http.StatusNotFound {
		t.Fatalf("revoking another user's token: want 404, got %d: %s", w.Code, w.Body.String())
	}
	var still entity.APIToken
	if err := gdb.First(&still, other.ID).Error; err != nil {
		t.Fatal(err)
	}
	if still.RevokedAt != nil {
		t.Fatalf("another user's token was revoked")
	}

	w = doJSON(r, http.MethodDelete, "/api-tokens/not-a-number", "", "admin")
	if w.Code != http.StatusBadRequest {
		t.Fatalf("invalid id: want 400, got %d", w.Code)
	}
}

func TestCreateAPITokenWithOperationAllowlist(t *testing.T) {
	r, _, _ := newTestEnv(t)

	w := doJSON(r, http.MethodPost, "/api-tokens",
		`{"name":"mcp-write","role":"operator","scope":"write","operation_allowlist":["client.suspend","client.restore","client.suspend"]}`, "admin")
	if w.Code != http.StatusCreated {
		t.Fatalf("create with allowlist: want 201, got %d: %s", w.Code, w.Body.String())
	}
	var created struct {
		Data struct {
			Token struct {
				Scope              string   `json:"scope"`
				OperationAllowlist []string `json:"operation_allowlist"`
			} `json:"token"`
		} `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &created); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if got := strings.Join(created.Data.Token.OperationAllowlist, ","); got != "client.suspend,client.restore" {
		t.Fatalf("response allowlist = %q", got)
	}

	// Omitted allowlist serializes as [] (not null) and defaults to fail-closed.
	w = doJSON(r, http.MethodPost, "/api-tokens", `{"name":"plain","role":"viewer","scope":"read"}`, "admin")
	if w.Code != http.StatusCreated {
		t.Fatalf("create without allowlist: want 201, got %d: %s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), `"operation_allowlist":[]`) || !strings.Contains(w.Body.String(), `"unrestricted_writes":false`) {
		t.Fatalf("default allowlist/unrestricted_writes mismatch: %s", w.Body.String())
	}

	// Explicit unrestricted_writes opt-in succeeds for write tokens.
	w = doJSON(r, http.MethodPost, "/api-tokens",
		`{"name":"all-writes","role":"operator","scope":"write","unrestricted_writes":true}`, "admin")
	if w.Code != http.StatusCreated {
		t.Fatalf("create unrestricted write token: want 201, got %d: %s", w.Code, w.Body.String())
	}
	var unrestricted struct {
		Data struct {
			Token struct {
				Scope              string   `json:"scope"`
				OperationAllowlist []string `json:"operation_allowlist"`
				UnrestrictedWrites bool     `json:"unrestricted_writes"`
			} `json:"token"`
		} `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &unrestricted); err != nil {
		t.Fatalf("decode unrestricted: %v", err)
	}
	if !unrestricted.Data.Token.UnrestrictedWrites || unrestricted.Data.Token.Scope != "write" || len(unrestricted.Data.Token.OperationAllowlist) != 0 {
		t.Fatalf("unexpected unrestricted token response: %+v", unrestricted.Data.Token)
	}

	// Invalid allowlist entries, conflicting flags and read-scope flags are rejected.
	for _, body := range []string{
		`{"name":"bad","role":"operator","scope":"write","operation_allowlist":["system.env_config"]}`,
		`{"name":"bad","role":"operator","scope":"write","operation_allowlist":["get_client"]}`,
		`{"name":"bad","role":"operator","scope":"read","operation_allowlist":["client.suspend"]}`,
		`{"name":"bad","role":"operator","scope":"write","operation_allowlist":[""]}`,
		`{"name":"bad","role":"operator","scope":"read","unrestricted_writes":true}`,
		`{"name":"bad","role":"operator","scope":"write","unrestricted_writes":true,"operation_allowlist":["client.suspend"]}`,
	} {
		w = doJSON(r, http.MethodPost, "/api-tokens", body, "admin")
		if w.Code != http.StatusBadRequest {
			t.Errorf("body %s: want 400, got %d: %s", body, w.Code, w.Body.String())
		}
	}
}
