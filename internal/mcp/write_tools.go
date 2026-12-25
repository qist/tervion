package mcp

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/qist/tervion/internal/operation"
)

const changePlanTTL = 5 * time.Minute

type planChangeInput struct {
	Operation string `json:"operation" jsonschema:"write operation ID from the Operation Catalog (currently client.suspend or client.restore)"`
	ID        int64  `json:"id" jsonschema:"target object ID (positive integer; client ID for client.suspend/client.restore)"`
}

type confirmChangeInput struct {
	OperationID  string `json:"operation_id" jsonschema:"pending change ID returned by plan_change (starts with chg_)"`
	ConfirmToken string `json:"confirm_token" jsonschema:"one-time confirm token returned by plan_change"`
	Operation    string `json:"operation,omitempty" jsonschema:"optional expected operation ID; if supplied it must match the planned operation digest"`
	ID           int64  `json:"id,omitempty" jsonschema:"optional expected target ID; if supplied it must match the planned parameter digest"`
}

type pendingChange struct {
	PlanID       string // one-time handle returned as operation_id to the caller
	OperationID  string // Operation Catalog ID, e.g. client.suspend
	TargetID     int64
	Method       string
	Path         string
	InspectPath  string
	Digest       string
	ConfirmToken string
	Summary      string
	Before       any
	CreatedAt    time.Time
	ExpiresAt    time.Time
}

type changeStore struct {
	mu    sync.Mutex
	plans map[string]*pendingChange
	now   func() time.Time
}

func newChangeStore() *changeStore {
	return &changeStore{plans: map[string]*pendingChange{}, now: time.Now}
}

func (s *changeStore) put(p *pendingChange) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.plans == nil {
		s.plans = map[string]*pendingChange{}
	}
	now := s.now()
	for id, old := range s.plans {
		if !now.Before(old.ExpiresAt) {
			delete(s.plans, id)
		}
	}
	s.plans[p.PlanID] = p
}

// consume validates and removes a pending change (one-time use). Failed
// token checks leave the plan intact; parameter/digest mismatches invalidate
// it to prevent probing or replaying tampered plans.
func (s *changeStore) consume(planID, confirmToken, claimedOp string, claimedID int64) (*pendingChange, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, ok := s.plans[planID]
	if !ok {
		return nil, errors.New("operation_id is invalid, already used, or expired; call plan_change again")
	}
	if !s.now().Before(p.ExpiresAt) {
		delete(s.plans, planID)
		return nil, errors.New("change plan expired; call plan_change again")
	}
	if subtle.ConstantTimeCompare([]byte(p.ConfirmToken), []byte(confirmToken)) != 1 {
		return nil, errors.New("confirm_token mismatch")
	}
	if claimedOp != "" && claimedOp != p.OperationID {
		delete(s.plans, planID)
		return nil, errors.New("argument digest mismatch: operation does not match the plan")
	}
	if claimedID != 0 && claimedID != p.TargetID {
		delete(s.plans, planID)
		return nil, errors.New("argument digest mismatch: id does not match the plan")
	}
	expected := changeDigest(p.OperationID, p.Method, p.Path, p.InspectPath, p.TargetID)
	if expected != p.Digest {
		delete(s.plans, planID)
		return nil, errors.New("argument digest mismatch: plan integrity check failed")
	}
	delete(s.plans, planID)
	return p, nil
}

func changeDigest(opID, method, path, inspectPath string, targetID int64) string {
	payload := struct {
		Operation   string `json:"operation"`
		Method      string `json:"method"`
		Path        string `json:"path"`
		InspectPath string `json:"inspect_path"`
		TargetID    int64  `json:"target_id"`
	}{
		Operation: opID, Method: method, Path: path, InspectPath: inspectPath, TargetID: targetID,
	}
	b, _ := json.Marshal(payload)
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

func randomHandle(prefix string, n int) (string, error) {
	buf := make([]byte, n)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return prefix + hex.EncodeToString(buf), nil
}

// stateSummary extracts a couple of human-readable fields for the change summary.
func stateSummary(v any) string {
	m, ok := v.(map[string]any)
	if !ok {
		return "unknown"
	}
	parts := []string{}
	for _, key := range []string{"status", "email", "username", "name"} {
		if raw, ok := m[key]; ok && raw != nil {
			if s := strings.TrimSpace(fmt.Sprint(raw)); s != "" {
				parts = append(parts, key+"="+s)
			}
		}
	}
	if len(parts) == 0 {
		return "unknown"
	}
	return strings.Join(parts, ", ")
}

func addWriteTool[In any](s *sdk.Server, name, description string, destructive, idempotent bool, h func(context.Context, In) (any, error)) {
	openWorld := false
	destructiveHint := destructive
	sdk.AddTool(s, &sdk.Tool{
		Name:        name,
		Description: description,
		Annotations: &sdk.ToolAnnotations{
			ReadOnlyHint:    false,
			DestructiveHint: &destructiveHint,
			IdempotentHint:  idempotent,
			OpenWorldHint:   &openWorld,
		},
	}, func(ctx context.Context, _ *sdk.CallToolRequest, in In) (*sdk.CallToolResult, any, error) {
		out, err := h(ctx, in)
		if err != nil {
			return nil, nil, err
		}
		if out == nil {
			out = map[string]any{}
		}
		return nil, out, nil
	})
}

func registerWriteTools(s *sdk.Server, c *Client) {
	changes := newChangeStore()

	addWriteTool(s, "plan_change",
		"Plan a reversible A-grade write operation without executing it. Validates the operation against the Operation Catalog, reads the current object state, and returns a change preview with a one-time operation_id, confirm_token, digest and expiry. Only client.suspend and client.restore are currently open; C-level/unknown operations are hard-denied. After showing the preview, call confirm_change only when the user explicitly confirms.",
		false, false,
		func(ctx context.Context, in planChangeInput) (any, error) {
			opID := strings.TrimSpace(in.Operation)
			op, ok := operation.ByID(opID)
			if !ok || op.Grade == operation.GradeRead || op.Grade == operation.GradeC {
				return nil, fmt.Errorf("operation %q is not an allowed write operation; only A-grade catalog operations (client.suspend, client.restore) can be planned", opID)
			}
			if op.Grade == operation.GradeB {
				return nil, fmt.Errorf("operation %q is B-grade and requires out-of-band approval, which is not enabled", opID)
			}
			if op.Grade != operation.GradeA {
				return nil, fmt.Errorf("operation %q is not an allowed A-grade write operation", opID)
			}
			if in.ID <= 0 {
				return nil, errors.New("id must be a positive integer")
			}
			path, err := operation.ExpandPath(op, in.ID)
			if err != nil {
				return nil, err
			}
			if matched, ok := operation.MatchWrite(op.Method, path); !ok || matched.ID != op.ID {
				return nil, fmt.Errorf("operation %q did not resolve to its registered catalog path", opID)
			}
			inspectPath, err := operation.ExpandInspectPath(op, in.ID)
			if err != nil {
				return nil, err
			}
			before, err := c.Do(ctx, http.MethodGet, inspectPath, nil, nil)
			if err != nil {
				return nil, fmt.Errorf("failed to read current state before planning %s: %w", opID, err)
			}
			planID, err := randomHandle("chg_", 16)
			if err != nil {
				return nil, fmt.Errorf("generate operation_id: %w", err)
			}
			confirmToken, err := randomHandle("", 24)
			if err != nil {
				return nil, fmt.Errorf("generate confirm_token: %w", err)
			}
			now := changes.now()
			digest := changeDigest(op.ID, op.Method, path, inspectPath, in.ID)
			pl := &pendingChange{
				PlanID:       planID,
				OperationID:  op.ID,
				TargetID:     in.ID,
				Method:       op.Method,
				Path:         path,
				InspectPath:  inspectPath,
				Digest:       digest,
				ConfirmToken: confirmToken,
				Summary:      fmt.Sprintf("%s #%d (current: %s)", op.Summary, in.ID, stateSummary(before)),
				Before:       before,
				CreatedAt:    now,
				ExpiresAt:    now.Add(changePlanTTL),
			}
			changes.put(pl)
			return map[string]any{
				"status":        "planned",
				"operation_id":  planID,
				"operation":     op.ID,
				"risk":          op.Grade,
				"target_id":     in.ID,
				"summary":       pl.Summary,
				"before":        before,
				"digest":        digest,
				"confirm_token": confirmToken,
				"expires_at":    pl.ExpiresAt.UTC().Format(time.RFC3339),
				"next":          "Show this preview to the user. Only after explicit confirmation, call confirm_change with operation_id and confirm_token. The plan is one-time and expires in 5 minutes.",
			}, nil
		})

	addWriteTool(s, "confirm_change",
		"Commit a previously planned change. Verifies the one-time confirm_token, expiry, optional operation/id against the plan digest, then sends the registered write request with the MCP operation attribution header. Call only after the user explicitly confirmed the plan from plan_change.",
		false, false,
		func(ctx context.Context, in confirmChangeInput) (any, error) {
			planID := strings.TrimSpace(in.OperationID)
			token := strings.TrimSpace(in.ConfirmToken)
			if planID == "" || token == "" {
				return nil, errors.New("operation_id and confirm_token are required")
			}
			claimedOp := strings.TrimSpace(in.Operation)
			pl, err := changes.consume(planID, token, claimedOp, in.ID)
			if err != nil {
				return nil, err
			}
			res, err := c.DoWithOperation(ctx, pl.Method, pl.Path, nil, nil, pl.OperationID)
			if err != nil {
				return nil, fmt.Errorf("panel rejected confirmed operation %s: %w", pl.OperationID, err)
			}
			out := map[string]any{
				"status":       "applied",
				"operation_id": planID,
				"operation":    pl.OperationID,
				"risk":         operation.GradeA,
				"target_id":    pl.TargetID,
				"summary":      pl.Summary,
				"digest":       pl.Digest,
				"before":       pl.Before,
				"panel_result": res,
			}
			if after, aerr := c.Do(ctx, http.MethodGet, pl.InspectPath, nil, nil); aerr == nil {
				out["after"] = after
			} else {
				out["after_error"] = aerr.Error()
			}
			return out, nil
		})
}
