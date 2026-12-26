package mcp

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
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
	OperationID string `json:"operation_id" jsonschema:"pending change ID returned by plan_change (starts with chg_)"`
	Operation   string `json:"operation,omitempty" jsonschema:"optional expected operation ID; if supplied it must match the planned operation digest"`
	ID          int64  `json:"id,omitempty" jsonschema:"optional expected target ID; if supplied it must match the planned parameter digest"`
}

// confirmRequestSchema is the form schema shown to the human by the MCP
// client when confirm_change asks for explicit confirmation (elicitation).
// The model never sees or fills this form: the client's UI prompts the user.
var confirmRequestSchema = map[string]any{
	"type": "object",
	"properties": map[string]any{
		"confirm": map[string]any{
			"type":        "boolean",
			"title":       "确认执行此变更",
			"description": "勾选表示已核对变更摘要并同意立即执行",
		},
	},
	"required": []string{"confirm"},
}

const (
	elicitConfirmID      = "confirm"
	confirmDeniedMessage = "user did not confirm the change; no write request was sent"
)

type pendingChange struct {
	PlanID      string // one-time handle returned as operation_id to the caller
	OperationID string // Operation Catalog ID, e.g. client.suspend
	TargetID    int64
	Method      string
	Path        string
	InspectPath string
	Digest      string
	Summary     string
	Before      any
	CreatedAt   time.Time
	ExpiresAt   time.Time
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

// lookupLocked validates a pending plan without consuming it. Failed
// operation/digest claims invalidate the plan to prevent probing or replaying
// tampered plans; a missing/expired plan is reported as an error. Callers must
// hold s.mu.
func (s *changeStore) lookupLocked(planID, claimedOp string, claimedID int64) (*pendingChange, error) {
	p, ok := s.plans[planID]
	if !ok {
		return nil, errors.New("operation_id is invalid, already used, or expired; call plan_change again")
	}
	if !s.now().Before(p.ExpiresAt) {
		delete(s.plans, planID)
		return nil, errors.New("change plan expired; call plan_change again")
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
	return p, nil
}

// peek validates a plan and returns it without consuming it. It is used on the
// first confirm_change round to build the user-facing confirmation prompt.
func (s *changeStore) peek(planID, claimedOp string, claimedID int64) (*pendingChange, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.lookupLocked(planID, claimedOp, claimedID)
}

// consume validates and removes a pending change (one-time use). It is called
// only after the human explicitly accepted the confirmation prompt.
func (s *changeStore) consume(planID, claimedOp string, claimedID int64) (*pendingChange, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, err := s.lookupLocked(planID, claimedOp, claimedID)
	if err != nil {
		return nil, err
	}
	delete(s.plans, planID)
	return p, nil
}

// discard removes a pending change, e.g. after the user declined or cancelled
// the confirmation prompt, so a stale plan cannot be replayed without re-planning.
func (s *changeStore) discard(planID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.plans, planID)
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

// supportsFormElicitation reports whether the connected client advertised
// form elicitation support. Mirrors the SDK's backward-compatible rule: when
// both form and URL capabilities are nil, form elicitation is assumed.
func supportsFormElicitation(req *sdk.CallToolRequest) bool {
	ss, ok := req.GetSession().(*sdk.ServerSession)
	if !ok {
		return false
	}
	ip := ss.InitializeParams()
	if ip == nil || ip.Capabilities == nil || ip.Capabilities.Elicitation == nil {
		return false
	}
	caps := ip.Capabilities.Elicitation
	return caps.Form != nil || caps.URL == nil
}

func confirmPromptMessage(pl *pendingChange) string {
	return fmt.Sprintf(
		"请确认是否立即执行以下 TERVION 写操作：\n操作: %s（%s 级可逆）\n%s\n计划 ID: %s\n确认后将立即调用面板 API 并记入审计；拒绝或取消不会产生任何变更。",
		pl.OperationID, operation.GradeA, pl.Summary, pl.PlanID,
	)
}

func addWriteTool[In any](s *sdk.Server, name, description string, destructive, idempotent bool, h func(context.Context, *sdk.CallToolRequest, In) (any, error)) {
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
	}, func(ctx context.Context, req *sdk.CallToolRequest, in In) (*sdk.CallToolResult, any, error) {
		out, err := h(ctx, req, in)
		if err != nil {
			return nil, nil, err
		}
		if out == nil {
			return nil, map[string]any{}, nil
		}
		if cr, ok := out.(*sdk.CallToolResult); ok {
			return cr, nil, nil
		}
		return nil, out, nil
	})
}

func registerWriteTools(s *sdk.Server, c *Client) {
	changes := newChangeStore()

	addWriteTool(s, "plan_change",
		"Plan a reversible A-grade write operation without executing it. Validates the operation against the Operation Catalog, reads the current object state, and returns a change preview with a one-time operation_id, digest and expiry (no confirm token is ever returned to the model). Only client.suspend and client.restore are currently open; C-level/unknown operations are hard-denied. After showing the preview to the user and the user explicitly agrees, call confirm_change with operation_id; confirm_change will ask the user directly in the MCP client UI and only runs the write if the user confirms there.",
		false, false,
		func(ctx context.Context, _ *sdk.CallToolRequest, in planChangeInput) (any, error) {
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
			now := changes.now()
			digest := changeDigest(op.ID, op.Method, path, inspectPath, in.ID)
			pl := &pendingChange{
				PlanID:      planID,
				OperationID: op.ID,
				TargetID:    in.ID,
				Method:      op.Method,
				Path:        path,
				InspectPath: inspectPath,
				Digest:      digest,
				Summary:     fmt.Sprintf("%s #%d (current: %s)", op.Summary, in.ID, stateSummary(before)),
				Before:      before,
				CreatedAt:   now,
				ExpiresAt:   now.Add(changePlanTTL),
			}
			changes.put(pl)
			return map[string]any{
				"status":       "planned",
				"operation_id": planID,
				"operation":    op.ID,
				"risk":         op.Grade,
				"target_id":    in.ID,
				"summary":      pl.Summary,
				"before":       before,
				"digest":       digest,
				"expires_at":   pl.ExpiresAt.UTC().Format(time.RFC3339),
				"next":         "Show this preview to the user. Only after the user explicitly agrees, call confirm_change with operation_id. The MCP client will then ask the user to confirm directly; without an accepting user in the client UI no write happens. The plan is one-time and expires in 5 minutes.",
			}, nil
		})

	addWriteTool(s, "confirm_change",
		"Commit a previously planned change. Requires an explicit confirmation from the human via the MCP client's elicitation form: on the first round it returns an input request showing the planned operation, target and summary; the write executes only when the user accepts and ticks the confirm checkbox. Without client elicitation support, or if the user declines/cancels or the plan expired, nothing is written. Verifies optional operation/id against the plan digest and sends the registered write request with the MCP operation attribution header.",
		true, false,
		func(ctx context.Context, req *sdk.CallToolRequest, in confirmChangeInput) (any, error) {
			planID := strings.TrimSpace(in.OperationID)
			if planID == "" {
				return nil, errors.New("operation_id is required")
			}
			claimedOp := strings.TrimSpace(in.Operation)

			// First round: validate the plan (without consuming it) and ask the
			// client to collect explicit confirmation from the human user.
			if len(req.Params.InputResponses) == 0 {
				pl, err := changes.peek(planID, claimedOp, in.ID)
				if err != nil {
					return nil, err
				}
				if !supportsFormElicitation(req) {
					return nil, errors.New("user confirmation is unavailable: this MCP client does not support elicitation, so the write operation was not executed; use a client with elicitation support or apply the change in the panel UI")
				}
				return &sdk.CallToolResult{
					InputRequests: sdk.InputRequestMap{
						elicitConfirmID: &sdk.ElicitParams{
							Message:         confirmPromptMessage(pl),
							RequestedSchema: confirmRequestSchema,
						},
					},
				}, nil
			}

			// Retry round: the client has fulfilled the elicitation request.
			// Only a human accepting the form with confirm=true permits the write.
			rawResp, ok := req.Params.InputResponses[elicitConfirmID]
			elicitRes, isElicit := rawResp.(*sdk.ElicitResult)
			if !ok || !isElicit || elicitRes == nil {
				return nil, errors.New("user confirmation response is missing or invalid; no write request was sent")
			}
			if elicitRes.Action != "accept" {
				changes.discard(planID)
				return nil, fmt.Errorf("%s (user action: %s); call plan_change again to start a new plan", confirmDeniedMessage, elicitRes.Action)
			}
			confirmed, _ := elicitRes.Content["confirm"].(bool)
			if !confirmed {
				changes.discard(planID)
				return nil, errors.New(confirmDeniedMessage + ": the confirm checkbox was not ticked")
			}
			pl, err := changes.consume(planID, claimedOp, in.ID)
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
