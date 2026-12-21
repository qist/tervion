package middleware

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	apitoken "github.com/qist/tervion/internal/service/apitoken"
)

type stubAPITokenAuth struct {
	principals map[string]*apitoken.Principal
	errs       map[string]error
}

func (s *stubAPITokenAuth) Authenticate(_ context.Context, raw string) (*apitoken.Principal, error) {
	if err, ok := s.errs[raw]; ok {
		return nil, err
	}
	if p, ok := s.principals[raw]; ok {
		return p, nil
	}
	return nil, apitoken.ErrInvalidToken
}

func setupAPITokenProbe(t *testing.T, auth APITokenAuthenticator) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)
	old := apiTokenAuthenticator
	SetAPITokenAuthenticator(auth)
	t.Cleanup(func() { SetAPITokenAuthenticator(old) })

	r := gin.New()
	r.Use(AuthRequired())
	r.Any("/probe", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"user_id":         c.GetInt64("user_id"),
			"username":        c.GetString("username"),
			"role":            c.GetString("role"),
			"api_token_id":    c.GetInt64("api_token_id"),
			"api_token_scope": c.GetString("api_token_scope"),
		})
	})
	return r
}

func probeRequest(r http.Handler, method, token string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, "/probe", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestAuthRequiredAPITokenReadScope(t *testing.T) {
	r := setupAPITokenProbe(t, &stubAPITokenAuth{principals: map[string]*apitoken.Principal{
		"tv_read": {TokenID: 9, UserID: 7, Username: "ops", Role: "operator", Scope: apitoken.ScopeRead},
	}})

	w := probeRequest(r, http.MethodGet, "tv_read")
	if w.Code != http.StatusOK {
		t.Fatalf("GET with read token should be 200, got %d: %s", w.Code, w.Body.String())
	}
	var body struct {
		UserID        int64  `json:"user_id"`
		Username      string `json:"username"`
		Role          string `json:"role"`
		APITokenID    int64  `json:"api_token_id"`
		APITokenScope string `json:"api_token_scope"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if body.UserID != 7 || body.Username != "ops" || body.Role != "operator" || body.APITokenID != 9 || body.APITokenScope != "read" {
		t.Fatalf("context not populated from principal: %+v", body)
	}

	w = probeRequest(r, http.MethodPost, "tv_read")
	if w.Code != http.StatusForbidden {
		t.Fatalf("POST with read-only token should be 403, got %d: %s", w.Code, w.Body.String())
	}
	var apiErr struct {
		Code string `json:"code"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &apiErr)
	if apiErr.Code != "API_TOKEN_READ_ONLY" {
		t.Fatalf("expected API_TOKEN_READ_ONLY, got %q", apiErr.Code)
	}
}

func TestAuthRequiredAPITokenWriteScope(t *testing.T) {
	r := setupAPITokenProbe(t, &stubAPITokenAuth{principals: map[string]*apitoken.Principal{
		"tv_write": {TokenID: 10, UserID: 7, Username: "ops", Role: "operator", Scope: apitoken.ScopeWrite},
	}})
	if w := probeRequest(r, http.MethodPost, "tv_write"); w.Code != http.StatusOK {
		t.Fatalf("POST with write token should be 200, got %d: %s", w.Code, w.Body.String())
	}
	if w := probeRequest(r, http.MethodDelete, "tv_write"); w.Code != http.StatusOK {
		t.Fatalf("DELETE with write token should be 200, got %d: %s", w.Code, w.Body.String())
	}
}

func TestAuthRequiredAPITokenErrors(t *testing.T) {
	auth := &stubAPITokenAuth{
		principals: map[string]*apitoken.Principal{},
		errs: map[string]error{
			"tv_expired":  apitoken.ErrExpired,
			"tv_revoked":  apitoken.ErrRevoked,
			"tv_disabled": apitoken.ErrForbidden,
		},
	}
	r := setupAPITokenProbe(t, auth)
	cases := []struct {
		token string
		code  int
		err   string
	}{
		{"tv_expired", http.StatusUnauthorized, "API_TOKEN_EXPIRED"},
		{"tv_revoked", http.StatusUnauthorized, "API_TOKEN_REVOKED"},
		{"tv_disabled", http.StatusForbidden, "API_TOKEN_FORBIDDEN"},
		{"tv_unknown", http.StatusUnauthorized, "INVALID_API_TOKEN"},
	}
	for _, tc := range cases {
		w := probeRequest(r, http.MethodGet, tc.token)
		if w.Code != tc.code {
			t.Fatalf("%s: want %d, got %d (%s)", tc.token, tc.code, w.Code, w.Body.String())
		}
		var apiErr struct {
			Code string `json:"code"`
		}
		_ = json.Unmarshal(w.Body.Bytes(), &apiErr)
		if apiErr.Code != tc.err {
			t.Fatalf("%s: want code %s, got %q", tc.token, tc.err, apiErr.Code)
		}
	}
}

func TestAuthRequiredAPITokenNotConfigured(t *testing.T) {
	r := setupAPITokenProbe(t, nil)
	w := probeRequest(r, http.MethodGet, "tv_anything")
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("want 401, got %d", w.Code)
	}
	var apiErr struct {
		Code string `json:"code"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &apiErr)
	if apiErr.Code != "API_TOKEN_NOT_CONFIGURED" {
		t.Fatalf("want API_TOKEN_NOT_CONFIGURED, got %q", apiErr.Code)
	}
}
