// Package mcpapproval implements one-time, digest-bound approval codes for
// B-grade MCP write operations. Administrators generate a code in the panel
// after reviewing an AI-planned change; the panel enforces the code (plus
// operation/target/digest match and single use) on the write request itself,
// so the approval is a real security boundary rather than UI UX.
package mcpapproval

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/qist/tervion/internal/model/entity"
	"github.com/qist/tervion/internal/operation"
	"github.com/qist/tervion/internal/store/repository"
)

// CodePrefix identifies MCP approval codes (tva_ = tervion approval).
const CodePrefix = "tva_"

const (
	defaultTTLMinutes = 15
	minTTLMinutes     = 5
	maxTTLMinutes     = 60
)

var (
	ErrInvalidInput = errors.New("invalid input")
	ErrNotFound     = errors.New("approval not found")
	// ErrInvalid covers unknown / malformed codes; the middleware maps it to
	// API_TOKEN_APPROVAL_INVALID.
	ErrInvalid = errors.New("invalid approval code")
	ErrUsed    = errors.New("approval code was already used")
	ErrExpired = errors.New("approval code expired")
	// ErrMismatch covers operation/target/digest binding failures.
	ErrMismatch = errors.New("approval does not match this planned change")
)

var digestRE = regexp.MustCompile(`^[0-9a-f]{64}$`)

// Service creates and validates MCP change approvals.
type Service struct {
	repo *repository.MCPChangeApprovalRepository
	now  func() time.Time
}

// NewService builds the approval service.
func NewService(repo *repository.MCPChangeApprovalRepository) *Service {
	return &Service{repo: repo, now: time.Now}
}

// CreateInput is the administrator-facing creation payload.
type CreateInput struct {
	Operation  string `json:"operation"`   // B-grade Operation Catalog ID
	TargetID   int64  `json:"target_id"`   // object ID; 0 for ID-less operations
	Digest     string `json:"digest"`      // plan digest shown by plan_change
	TTLMinutes int    `json:"ttl_minutes"` // 5–60, default 15
	Remark     string `json:"remark"`      // optional note, max 200 chars
}

// Created returns the stored row plus the plaintext code (shown once).
type Created struct {
	Approval  *entity.MCPChangeApproval `json:"approval"`
	Plaintext string                    `json:"plaintext"`
	Warning   string                    `json:"warning"`
}

// Create issues a new one-time approval code for a B-grade operation. The
// digest binds the approval to the exact planned change the administrator
// reviewed (same value plan_change returned).
func (s *Service) Create(ctx context.Context, userID int64, in CreateInput) (*Created, error) {
	op, ok := operation.ByID(strings.TrimSpace(in.Operation))
	if !ok || op.Grade != operation.GradeB {
		return nil, fmt.Errorf("%w: operation %q is not a registered B-grade write operation", ErrInvalidInput, in.Operation)
	}
	digest := strings.ToLower(strings.TrimSpace(in.Digest))
	if !digestRE.MatchString(digest) {
		return nil, fmt.Errorf("%w: digest must be the 64-hex argument digest returned by plan_change", ErrInvalidInput)
	}
	target := in.TargetID
	if target < 0 || (operation.RequiresID(op) && target <= 0) {
		return nil, fmt.Errorf("%w: target_id must be a positive integer for operation %s", ErrInvalidInput, op.ID)
	}
	remark := strings.TrimSpace(in.Remark)
	if len(remark) > 200 {
		return nil, fmt.Errorf("%w: remark must be at most 200 characters", ErrInvalidInput)
	}
	ttl := in.TTLMinutes
	if ttl <= 0 {
		ttl = defaultTTLMinutes
	}
	if ttl < minTTLMinutes {
		ttl = minTTLMinutes
	}
	if ttl > maxTTLMinutes {
		ttl = maxTTLMinutes
	}
	code, prefix, hash, err := generate()
	if err != nil {
		return nil, fmt.Errorf("generate approval code: %w", err)
	}
	now := s.now()
	row := &entity.MCPChangeApproval{
		OperationID: op.ID,
		TargetID:    target,
		Digest:      digest,
		CodeHash:    hash,
		CodePrefix:  prefix,
		Remark:      remark,
		CreatedBy:   userID,
		ExpiresAt:   now.Add(time.Duration(ttl) * time.Minute),
	}
	if err := s.repo.Create(ctx, row); err != nil {
		return nil, err
	}
	return &Created{
		Approval:  row,
		Plaintext: code,
		Warning:   "save this approval code now; it will not be shown again",
	}, nil
}

// Validate checks a plaintext approval code against the concrete write request
// (operation, target and recomputed digest) and consumes it atomically. It
// returns the approval ID for audit attribution.
func (s *Service) Validate(ctx context.Context, rawCode, operationID string, targetID int64, digest string) (int64, error) {
	if !strings.HasPrefix(rawCode, CodePrefix) {
		return 0, ErrInvalid
	}
	row, err := s.repo.GetByCodeHash(ctx, hashToken(rawCode))
	if err != nil {
		return 0, ErrInvalid
	}
	if row.RevokedAt != nil {
		return 0, ErrInvalid
	}
	if row.UsedAt != nil {
		return 0, ErrUsed
	}
	if s.now().After(row.ExpiresAt) {
		return 0, ErrExpired
	}
	if row.OperationID != operationID || row.TargetID != targetID || row.Digest != strings.ToLower(strings.TrimSpace(digest)) {
		return 0, ErrMismatch
	}
	if err := s.repo.Consume(ctx, row.ID, s.now()); err != nil {
		return 0, ErrUsed
	}
	return row.ID, nil
}

// List returns the caller's approvals (hashes and codes never exposed).
func (s *Service) List(ctx context.Context, userID int64) ([]entity.MCPChangeApproval, error) {
	return s.repo.ListByUser(ctx, userID)
}

// Revoke revokes one of the caller's own unused approvals.
func (s *Service) Revoke(ctx context.Context, userID, approvalID int64) error {
	row, err := s.repo.GetByID(ctx, approvalID)
	if err != nil {
		return ErrNotFound
	}
	if row.CreatedBy != userID {
		return ErrNotFound
	}
	return s.repo.Revoke(ctx, approvalID, s.now())
}

func generate() (plaintext, prefix, hash string, err error) {
	buf := make([]byte, 16)
	if _, err = rand.Read(buf); err != nil {
		return "", "", "", err
	}
	plaintext = CodePrefix + hex.EncodeToString(buf)
	prefix = plaintext[:len(CodePrefix)+8]
	return plaintext, prefix, hashToken(plaintext), nil
}

func hashToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}
