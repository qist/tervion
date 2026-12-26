// Package apitoken manages long-lived scoped API tokens for automation/MCP.
package apitoken

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/qist/tervion/internal/model/entity"
	"github.com/qist/tervion/internal/operation"
	"github.com/qist/tervion/internal/store/repository"
)

const (
	// TokenPrefix marks API tokens in Authorization headers so the auth
	// middleware can route them away from JWT parsing.
	TokenPrefix = "tv_"

	ScopeRead  = "read"
	ScopeWrite = "write"

	DefaultExpiryDays = 90
	MaxExpiryDays     = 365
)

var (
	ErrInvalidToken = errors.New("invalid api token")
	ErrExpired      = errors.New("api token expired")
	ErrRevoked      = errors.New("api token revoked")
	ErrForbidden    = errors.New("forbidden")
	ErrNotFound     = errors.New("api token not found")
	ErrInvalidInput = errors.New("invalid api token input")
)

// roleRank mirrors middleware.RankOf for the built-in admin roles. Kept local
// so this package has no dependency on the HTTP middleware layer.
var roleRank = map[string]int{
	"viewer":      10,
	"operator":    20,
	"admin":       30,
	"super_admin": 40,
}

// IsAPIToken reports whether raw looks like an API token (not a JWT).
func IsAPIToken(raw string) bool {
	return strings.HasPrefix(raw, TokenPrefix)
}

// Principal is the authenticated identity derived from an API token.
type Principal struct {
	TokenID            int64
	UserID             int64
	Username           string
	Role               string   // effective role = min(token role, current user role)
	Scope              string   // read | write
	OperationAllowlist []string // Operation Catalog write-operation IDs; empty denies writes unless UnrestrictedWrites is set
	UnrestrictedWrites bool     // explicit opt-in allowing all writes without an allowlist
}

// Service implements API token lifecycle and verification.
type Service struct {
	repo *repository.APITokenRepository
	now  func() time.Time
}

// NewService creates a new API token service.
func NewService(repo *repository.APITokenRepository) *Service {
	return &Service{repo: repo, now: time.Now}
}

// CreateInput is the request body for creating an API token.
type CreateInput struct {
	Name               string   `json:"name"`
	Role               string   `json:"role"`
	Scope              string   `json:"scope"`
	ExpiresInDays      *int     `json:"expires_in_days"`
	OperationAllowlist []string `json:"operation_allowlist"`
	UnrestrictedWrites bool     `json:"unrestricted_writes"`
}

// normalizeOperationAllowlist trims, de-duplicates, and validates the token's
// write-operation allowlist against the Operation Catalog. It returns nil for
// an empty allowlist; the panel-side guard treats that as fail-closed (no
// writes) unless the token also sets unrestricted_writes. Only scope=write
// tokens may carry entries.
func normalizeOperationAllowlist(raw []string, scope string) ([]string, error) {
	if len(raw) == 0 {
		return nil, nil
	}
	if scope != ScopeWrite {
		return nil, fmt.Errorf("%w: operation_allowlist requires scope=write", ErrInvalidInput)
	}
	out := make([]string, 0, len(raw))
	seen := make(map[string]bool, len(raw))
	for _, entry := range raw {
		id := strings.TrimSpace(entry)
		if id == "" {
			return nil, fmt.Errorf("%w: operation_allowlist contains an empty operation id", ErrInvalidInput)
		}
		if !operation.IsWriteOperation(id) {
			return nil, fmt.Errorf("%w: operation_allowlist contains unsupported write operation %q", ErrInvalidInput, id)
		}
		if seen[id] {
			continue
		}
		seen[id] = true
		out = append(out, id)
	}
	if len(out) == 0 {
		return nil, nil
	}
	return out, nil
}

// Created is returned once on creation and includes the plaintext token.
type Created struct {
	Token     *entity.APIToken `json:"token"`
	Plaintext string           `json:"plaintext"`
}

// Create issues a new API token for userID. callerRole caps the requested role:
// a token can never grant more privilege than its creator currently holds.
func (s *Service) Create(ctx context.Context, userID int64, callerRole string, input CreateInput) (*Created, error) {
	callerRank := roleRank[callerRole]
	if callerRank == 0 {
		return nil, ErrForbidden
	}

	name := strings.TrimSpace(input.Name)
	if name == "" {
		name = "ai-token"
	}
	if len(name) > 100 {
		return nil, fmt.Errorf("%w: name too long (max 100)", ErrInvalidInput)
	}

	role := strings.TrimSpace(input.Role)
	if role == "" {
		role = "viewer"
	}
	role = strings.ToLower(role)
	tokenRank := roleRank[role]
	if tokenRank == 0 {
		return nil, fmt.Errorf("%w: role must be viewer, operator, admin or super_admin", ErrInvalidInput)
	}
	if tokenRank > callerRank {
		return nil, fmt.Errorf("%w: token role exceeds caller role", ErrForbidden)
	}

	scope := strings.ToLower(strings.TrimSpace(input.Scope))
	if scope == "" {
		scope = ScopeRead
	}
	if scope != ScopeRead && scope != ScopeWrite {
		return nil, fmt.Errorf("%w: scope must be read or write", ErrInvalidInput)
	}
	if input.UnrestrictedWrites && scope != ScopeWrite {
		return nil, fmt.Errorf("%w: unrestricted_writes requires scope=write", ErrInvalidInput)
	}
	allowlist, err := normalizeOperationAllowlist(input.OperationAllowlist, scope)
	if err != nil {
		return nil, err
	}
	if input.UnrestrictedWrites && len(allowlist) > 0 {
		return nil, fmt.Errorf("%w: unrestricted_writes cannot be combined with a non-empty operation_allowlist", ErrInvalidInput)
	}

	days := DefaultExpiryDays
	if input.ExpiresInDays != nil {
		days = *input.ExpiresInDays
	}
	if days < 1 || days > MaxExpiryDays {
		return nil, fmt.Errorf("%w: expires_in_days must be between 1 and %d", ErrInvalidInput, MaxExpiryDays)
	}

	plaintext, prefix, hash, err := generate()
	if err != nil {
		return nil, err
	}
	now := s.now()
	expiresAt := now.Add(time.Duration(days) * 24 * time.Hour)

	row := &entity.APIToken{
		UserID:             userID,
		Name:               name,
		TokenHash:          hash,
		TokenPrefix:        prefix,
		Role:               role,
		Scope:              scope,
		OperationAllowlist: entity.StringList(allowlist),
		UnrestrictedWrites: input.UnrestrictedWrites,
		ExpiresAt:          &expiresAt,
		CreatedAt:          now,
		UpdatedAt:          now,
	}
	if err := s.repo.Create(ctx, row); err != nil {
		return nil, err
	}
	return &Created{Token: row, Plaintext: plaintext}, nil
}

// List returns the caller's tokens (hashes are never exposed by the entity).
func (s *Service) List(ctx context.Context, userID int64) ([]entity.APIToken, error) {
	return s.repo.ListByUser(ctx, userID)
}

// Revoke revokes one of the caller's own tokens.
func (s *Service) Revoke(ctx context.Context, userID, tokenID int64) error {
	row, err := s.repo.GetByID(ctx, tokenID)
	if err != nil {
		return ErrNotFound
	}
	if row.UserID != userID {
		return ErrNotFound
	}
	return s.repo.Revoke(ctx, tokenID, s.now())
}

// Authenticate validates a plaintext API token and returns the effective
// principal. It checks revocation, expiry, user status and caps the token role
// by the user's current role.
func (s *Service) Authenticate(ctx context.Context, raw string) (*Principal, error) {
	if !IsAPIToken(raw) {
		return nil, ErrInvalidToken
	}
	row, err := s.repo.GetByHash(ctx, hashToken(raw))
	if err != nil {
		return nil, ErrInvalidToken
	}
	now := s.now()
	if row.RevokedAt != nil {
		return nil, ErrRevoked
	}
	if row.ExpiresAt != nil && !now.Before(*row.ExpiresAt) {
		return nil, ErrExpired
	}
	user, err := s.repo.GetUserByID(ctx, row.UserID)
	if err != nil {
		return nil, ErrInvalidToken
	}
	if user.Status != 1 {
		return nil, ErrForbidden
	}
	effective := effectiveRole(row.Role, user.Role)
	if effective == "" {
		return nil, ErrForbidden
	}

	// Throttle last_used_at writes to avoid one DB write per MCP request.
	if row.LastUsedAt == nil || now.Sub(*row.LastUsedAt) > time.Minute {
		_ = s.repo.TouchLastUsed(ctx, row.ID, now)
	}

	var allowlist []string
	if len(row.OperationAllowlist) > 0 {
		allowlist = append([]string(nil), row.OperationAllowlist...)
	}
	return &Principal{
		TokenID:            row.ID,
		UserID:             user.ID,
		Username:           user.Username,
		Role:               effective,
		Scope:              row.Scope,
		OperationAllowlist: allowlist,
		UnrestrictedWrites: row.UnrestrictedWrites && row.Scope == ScopeWrite,
	}, nil
}

func effectiveRole(tokenRole, userRole string) string {
	tr, ur := roleRank[tokenRole], roleRank[userRole]
	if tr == 0 || ur == 0 {
		return ""
	}
	if tr <= ur {
		return tokenRole
	}
	return userRole
}

func generate() (plaintext, prefix, hash string, err error) {
	buf := make([]byte, 32)
	if _, err = rand.Read(buf); err != nil {
		return "", "", "", err
	}
	plaintext = TokenPrefix + hex.EncodeToString(buf)
	prefix = plaintext[:len(TokenPrefix)+8]
	return plaintext, prefix, hashToken(plaintext), nil
}

func hashToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}
