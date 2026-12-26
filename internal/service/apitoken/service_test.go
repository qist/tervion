package apitoken

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/qist/sqlite"
	"gorm.io/gorm"

	"github.com/qist/tervion/internal/model/entity"
	"github.com/qist/tervion/internal/store/repository"
)

func newTestService(t *testing.T) (*Service, *gorm.DB) {
	t.Helper()
	gdb, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Skipf("内存 SQLite 不可用（跳过）：%v", err)
	}
	if err := gdb.AutoMigrate(&entity.User{}, &entity.APIToken{}); err != nil {
		t.Fatalf("迁移失败：%v", err)
	}
	now := time.Now()
	users := []entity.User{
		{ID: 1, Username: "admin", PasswordHash: "x", Role: "admin", Status: 1, CreatedAt: now, UpdatedAt: now},
		{ID: 2, Username: "viewer", PasswordHash: "x", Role: "viewer", Status: 1, CreatedAt: now, UpdatedAt: now},
	}
	if err := gdb.Create(&users).Error; err != nil {
		t.Fatalf("seed users: %v", err)
	}
	return NewService(repository.NewAPITokenRepository(gdb)), gdb
}

func TestCreateAndAuthenticate(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()

	created, err := svc.Create(ctx, 1, "admin", CreateInput{Name: "mcp", Role: "viewer", Scope: ScopeRead})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if !strings.HasPrefix(created.Plaintext, TokenPrefix) || len(created.Plaintext) != len(TokenPrefix)+64 {
		t.Fatalf("unexpected plaintext token shape: %q", created.Plaintext)
	}
	if created.Token.TokenHash == created.Plaintext || created.Token.TokenHash != hashToken(created.Plaintext) {
		t.Fatalf("token hash must be stored hashed, not plaintext")
	}
	if created.Token.TokenPrefix == "" || !strings.HasPrefix(created.Plaintext, created.Token.TokenPrefix) {
		t.Fatalf("token prefix mismatch: %q", created.Token.TokenPrefix)
	}
	if created.Token.ExpiresAt == nil || time.Until(*created.Token.ExpiresAt) < 89*24*time.Hour {
		t.Fatalf("default expiry should be 90 days, got %v", created.Token.ExpiresAt)
	}

	p, err := svc.Authenticate(ctx, created.Plaintext)
	if err != nil {
		t.Fatalf("Authenticate: %v", err)
	}
	if p.UserID != 1 || p.Username != "admin" || p.Role != "viewer" || p.Scope != ScopeRead || p.TokenID != created.Token.ID {
		t.Fatalf("unexpected principal: %+v", p)
	}

	if _, err := svc.Authenticate(ctx, "not-a-tv-token"); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("non-tv token should be ErrInvalidToken, got %v", err)
	}
	if _, err := svc.Authenticate(ctx, TokenPrefix+"deadbeef"); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("unknown token should be ErrInvalidToken, got %v", err)
	}
}

func TestRoleCappedByCreatorAndCurrentUser(t *testing.T) {
	svc, gdb := newTestService(t)
	ctx := context.Background()

	if _, err := svc.Create(ctx, 2, "viewer", CreateInput{Role: "admin"}); !errors.Is(err, ErrForbidden) {
		t.Fatalf("viewer must not mint an admin token, got %v", err)
	}
	if _, err := svc.Create(ctx, 2, "client", CreateInput{Role: "viewer"}); !errors.Is(err, ErrForbidden) {
		t.Fatalf("unknown creator role must be rejected, got %v", err)
	}

	created, err := svc.Create(ctx, 1, "admin", CreateInput{Role: "admin", Scope: ScopeWrite, UnrestrictedWrites: true})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	p, err := svc.Authenticate(ctx, created.Plaintext)
	if err != nil {
		t.Fatalf("Authenticate: %v", err)
	}
	if p.Role != "admin" || p.Scope != ScopeWrite {
		t.Fatalf("expected admin/write principal, got %+v", p)
	}

	// Demoting the owner must immediately cap the token's effective role.
	if err := gdb.Model(&entity.User{}).Where("id = ?", 1).Update("role", "viewer").Error; err != nil {
		t.Fatal(err)
	}
	p, err = svc.Authenticate(ctx, created.Plaintext)
	if err != nil {
		t.Fatalf("Authenticate after demotion: %v", err)
	}
	if p.Role != "viewer" {
		t.Fatalf("demoted owner should cap token role to viewer, got %q", p.Role)
	}
}

func TestRevokeExpireDisableAndValidation(t *testing.T) {
	svc, gdb := newTestService(t)
	ctx := context.Background()

	created, err := svc.Create(ctx, 1, "admin", CreateInput{Name: "t", Role: "admin", Scope: ScopeRead})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if err := svc.Revoke(ctx, 2, created.Token.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("revoking another user's token must be ErrNotFound, got %v", err)
	}
	if err := svc.Revoke(ctx, 1, created.Token.ID); err != nil {
		t.Fatalf("Revoke: %v", err)
	}
	if _, err := svc.Authenticate(ctx, created.Plaintext); !errors.Is(err, ErrRevoked) {
		t.Fatalf("revoked token should be ErrRevoked, got %v", err)
	}

	expired, err := svc.Create(ctx, 1, "admin", CreateInput{Name: "exp", Role: "admin"})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	past := time.Now().Add(-time.Hour)
	if err := gdb.Model(&entity.APIToken{}).Where("id = ?", expired.Token.ID).Update("expires_at", past).Error; err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Authenticate(ctx, expired.Plaintext); !errors.Is(err, ErrExpired) {
		t.Fatalf("expired token should be ErrExpired, got %v", err)
	}

	disabled, err := svc.Create(ctx, 1, "admin", CreateInput{Name: "dis", Role: "admin"})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if err := gdb.Model(&entity.User{}).Where("id = ?", 1).Update("status", 0).Error; err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Authenticate(ctx, disabled.Plaintext); !errors.Is(err, ErrForbidden) {
		t.Fatalf("disabled owner should be ErrForbidden, got %v", err)
	}

	badDays := 0
	if _, err := svc.Create(ctx, 1, "admin", CreateInput{ExpiresInDays: &badDays}); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("zero expiry days should be ErrInvalidInput, got %v", err)
	}
	tooManyDays := MaxExpiryDays + 1
	if _, err := svc.Create(ctx, 1, "admin", CreateInput{ExpiresInDays: &tooManyDays}); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("overflow expiry days should be ErrInvalidInput, got %v", err)
	}
	if _, err := svc.Create(ctx, 1, "admin", CreateInput{Role: "viewer", Scope: "admin"}); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("invalid scope should be ErrInvalidInput, got %v", err)
	}
	if _, err := svc.Create(ctx, 1, "admin", CreateInput{Role: "root"}); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("unknown role should be ErrInvalidInput, got %v", err)
	}
}

func TestListOnlyOwnTokens(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()
	if _, err := svc.Create(ctx, 1, "admin", CreateInput{Name: "a1"}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Create(ctx, 2, "viewer", CreateInput{Name: "v1"}); err != nil {
		t.Fatal(err)
	}
	mine, err := svc.List(ctx, 1)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(mine) != 1 || mine[0].UserID != 1 || mine[0].Name != "a1" {
		t.Fatalf("unexpected token list: %+v", mine)
	}
}

func TestCreateWithOperationAllowlist(t *testing.T) {
	svc, gdb := newTestService(t)
	ctx := context.Background()

	created, err := svc.Create(ctx, 1, "admin", CreateInput{
		Name: "mcp-write", Role: "operator", Scope: ScopeWrite,
		OperationAllowlist: []string{" client.suspend ", "client.restore", "client.suspend"},
	})
	if err != nil {
		t.Fatalf("Create with allowlist: %v", err)
	}
	if got := strings.Join([]string(created.Token.OperationAllowlist), ","); got != "client.suspend,client.restore" {
		t.Fatalf("allowlist normalization = %q, want trimmed/deduped", got)
	}
	p, err := svc.Authenticate(ctx, created.Plaintext)
	if err != nil {
		t.Fatalf("Authenticate: %v", err)
	}
	if got := strings.Join(p.OperationAllowlist, ","); got != "client.suspend,client.restore" {
		t.Fatalf("principal allowlist = %q", got)
	}
	var stored entity.APIToken
	if err := gdb.First(&stored, created.Token.ID).Error; err != nil {
		t.Fatal(err)
	}
	if got := strings.Join([]string(stored.OperationAllowlist), ","); got != "client.suspend,client.restore" {
		t.Fatalf("stored allowlist = %q", got)
	}

	// An empty allowlist on a write token is fail-closed: it authenticates with
	// no allowlist and UnrestrictedWrites=false, so the guard denies all writes.
	free, err := svc.Create(ctx, 1, "admin", CreateInput{Name: "free", Role: "operator", Scope: ScopeWrite})
	if err != nil {
		t.Fatalf("Create without allowlist: %v", err)
	}
	p, err = svc.Authenticate(ctx, free.Plaintext)
	if err != nil {
		t.Fatalf("Authenticate free: %v", err)
	}
	if len(p.OperationAllowlist) != 0 || p.UnrestrictedWrites || free.Token.UnrestrictedWrites {
		t.Fatalf("free token should be fail-closed: principal=%+v token=%+v", p, free.Token)
	}

	// Explicit opt-in permits all writes without an allowlist.
	unrestricted, err := svc.Create(ctx, 1, "admin", CreateInput{
		Name: "unrestricted", Role: "operator", Scope: ScopeWrite, UnrestrictedWrites: true,
	})
	if err != nil {
		t.Fatalf("Create unrestricted: %v", err)
	}
	if !unrestricted.Token.UnrestrictedWrites || len(unrestricted.Token.OperationAllowlist) != 0 {
		t.Fatalf("unexpected unrestricted token: %+v", unrestricted.Token)
	}
	p, err = svc.Authenticate(ctx, unrestricted.Plaintext)
	if err != nil {
		t.Fatalf("Authenticate unrestricted: %v", err)
	}
	if !p.UnrestrictedWrites || len(p.OperationAllowlist) != 0 {
		t.Fatalf("unexpected unrestricted principal: %+v", p)
	}
	var storedUnrestricted entity.APIToken
	if err := gdb.First(&storedUnrestricted, unrestricted.Token.ID).Error; err != nil {
		t.Fatal(err)
	}
	if !storedUnrestricted.UnrestrictedWrites {
		t.Fatal("unrestricted_writes must be persisted")
	}

	// unrestricted_writes only applies to write tokens and cannot be combined
	// with a non-empty allowlist.
	if _, err := svc.Create(ctx, 1, "admin", CreateInput{
		Role: "operator", Scope: ScopeRead, UnrestrictedWrites: true,
	}); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("read scope with unrestricted_writes should be ErrInvalidInput, got %v", err)
	}
	if _, err := svc.Create(ctx, 1, "admin", CreateInput{
		Role: "operator", Scope: ScopeWrite, UnrestrictedWrites: true,
		OperationAllowlist: []string{"client.suspend"},
	}); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("unrestricted_writes with allowlist should be ErrInvalidInput, got %v", err)
	}

	// Read tokens cannot carry an allowlist.
	if _, err := svc.Create(ctx, 1, "admin", CreateInput{
		Role: "operator", Scope: ScopeRead, OperationAllowlist: []string{"client.suspend"},
	}); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("read scope with allowlist should be ErrInvalidInput, got %v", err)
	}

	badLists := [][]string{
		{"system.env_config"},
		{"client.delete"},
		{"get_client"},
		{"client.suspend", "system.db_config"},
		{""},
		{"  "},
		{"client.suspend", ""},
	}
	for _, bad := range badLists {
		if _, err := svc.Create(ctx, 1, "admin", CreateInput{
			Role: "operator", Scope: ScopeWrite, OperationAllowlist: bad,
		}); !errors.Is(err, ErrInvalidInput) {
			t.Errorf("allowlist %v should be ErrInvalidInput, got %v", bad, err)
		}
	}
}
