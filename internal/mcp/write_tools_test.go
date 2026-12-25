package mcp

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/qist/tervion/internal/operation"
)

func callToolJSON(t *testing.T, cs *sdk.ClientSession, name string, args map[string]any) (map[string]any, bool, string) {
	t.Helper()
	res, err := cs.CallTool(context.Background(), &sdk.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatalf("CallTool(%s): %v", name, err)
	}
	text := toolText(t, res)
	if res.IsError {
		return nil, true, text
	}
	var out map[string]any
	if err := json.Unmarshal([]byte(text), &out); err != nil {
		t.Fatalf("%s output is not JSON object: %v\n%s", name, err, text)
	}
	return out, false, text
}

func TestPlanAndConfirmChange(t *testing.T) {
	fp := newFakePanel(t)
	cs := newTestSession(t, fp)

	plan, isErr, text := callToolJSON(t, cs, "plan_change", map[string]any{"operation": "client.suspend", "id": 123})
	if isErr {
		t.Fatalf("plan_change failed: %s", text)
	}
	if plan["status"] != "planned" || plan["operation"] != "client.suspend" || plan["risk"] != "A" {
		t.Fatalf("unexpected plan preview: %+v", plan)
	}
	opID, _ := plan["operation_id"].(string)
	token, _ := plan["confirm_token"].(string)
	digest, _ := plan["digest"].(string)
	if !strings.HasPrefix(opID, "chg_") || token == "" || digest == "" {
		t.Fatalf("plan handles missing: %+v", plan)
	}
	before, _ := plan["before"].(map[string]any)
	if before["status"] != "active" {
		t.Fatalf("before state mismatch: %+v", before)
	}
	if before["password"] != "[REDACTED]" {
		t.Fatalf("plan preview must redact password: %+v", before)
	}
	if calls := fp.snapshotCalls(); len(calls) != 1 || calls[0] != "GET /api/v1/clients/123" {
		t.Fatalf("plan_change must only perform a GET; calls=%v", calls)
	}
	if h := fp.snapshotWriteHeaders(); len(h) != 0 {
		t.Fatalf("plan_change must not send writes: %v", h)
	}

	// Wrong confirm_token must fail and leave the plan and target untouched.
	_, isErr, text = callToolJSON(t, cs, "confirm_change", map[string]any{
		"operation_id": opID, "confirm_token": "wrong-token",
	})
	if !isErr || !strings.Contains(text, "confirm_token mismatch") {
		t.Fatalf("wrong token should fail with mismatch, got err=%v text=%s", isErr, text)
	}
	if status := fp.currentClientStatus(); status != "active" {
		t.Fatalf("wrong token changed state: %s", status)
	}

	applied, isErr, text := callToolJSON(t, cs, "confirm_change", map[string]any{
		"operation_id": opID, "confirm_token": token, "operation": "client.suspend", "id": 123,
	})
	if isErr {
		t.Fatalf("confirm_change failed: %s", text)
	}
	if applied["status"] != "applied" || applied["operation"] != "client.suspend" || applied["digest"] != digest {
		t.Fatalf("unexpected confirm result: %+v", applied)
	}
	after, _ := applied["after"].(map[string]any)
	if after["status"] != "suspended" {
		t.Fatalf("after state mismatch: %+v", applied)
	}
	if strings.Contains(text, "leak") {
		t.Fatalf("confirm result leaked sensitive value: %s", text)
	}
	if status := fp.currentClientStatus(); status != "suspended" {
		t.Fatalf("panel state = %s, want suspended", status)
	}
	headers := fp.snapshotWriteHeaders()
	if len(headers) != 1 || headers[0] != "POST /api/v1/clients/123/suspend op=client.suspend" {
		t.Fatalf("write attribution header mismatch: %v", headers)
	}
	calls := fp.snapshotCalls()
	wantCalls := []string{
		"GET /api/v1/clients/123",
		"POST /api/v1/clients/123/suspend",
		"GET /api/v1/clients/123",
	}
	if len(calls) != len(wantCalls) {
		t.Fatalf("calls = %v, want %v", calls, wantCalls)
	}
	for i := range wantCalls {
		if calls[i] != wantCalls[i] {
			t.Fatalf("calls = %v, want %v", calls, wantCalls)
		}
	}

	// The plan is one-time: replaying the confirm must fail with no new write.
	_, isErr, text = callToolJSON(t, cs, "confirm_change", map[string]any{
		"operation_id": opID, "confirm_token": token, "operation": "client.suspend", "id": 123,
	})
	if !isErr || !strings.Contains(text, "already used") {
		t.Fatalf("replay should fail, got err=%v text=%s", isErr, text)
	}
	if got := fp.snapshotWriteHeaders(); len(got) != 1 {
		t.Fatalf("replay must not send another write: %v", got)
	}

	// Restore round-trip via a fresh plan.
	plan, isErr, text = callToolJSON(t, cs, "plan_change", map[string]any{"operation": "client.restore", "id": 123})
	if isErr {
		t.Fatalf("plan_change(restore) failed: %s", text)
	}
	applied, isErr, text = callToolJSON(t, cs, "confirm_change", map[string]any{
		"operation_id": plan["operation_id"], "confirm_token": plan["confirm_token"],
	})
	if isErr {
		t.Fatalf("confirm_change(restore) failed: %s", text)
	}
	if applied["status"] != "applied" || applied["operation"] != "client.restore" {
		t.Fatalf("unexpected restore result: %+v", applied)
	}
	if status := fp.currentClientStatus(); status != "active" {
		t.Fatalf("panel state after restore = %s, want active", status)
	}
	headers = fp.snapshotWriteHeaders()
	if len(headers) != 2 || headers[1] != "POST /api/v1/clients/123/restore op=client.restore" {
		t.Fatalf("restore write header mismatch: %v", headers)
	}
}

func TestPlanChangeRejectsUnsupportedOperations(t *testing.T) {
	fp := newFakePanel(t)
	cs := newTestSession(t, fp)

	cases := []struct {
		name string
		args map[string]any
		want string
	}{
		{"env config", map[string]any{"operation": "system.env_config", "id": 123}, "not an allowed write operation"},
		{"unknown write", map[string]any{"operation": "client.delete", "id": 123}, "not an allowed write operation"},
		{"read op", map[string]any{"operation": "get_client", "id": 123}, "not an allowed write operation"},
		{"empty op", map[string]any{"operation": "", "id": 123}, "not an allowed write operation"},
		{"non-positive id", map[string]any{"operation": "client.suspend", "id": 0}, "positive integer"},
		{"negative id", map[string]any{"operation": "client.restore", "id": -5}, "positive integer"},
	}
	for _, tc := range cases {
		_, isErr, text := callToolJSON(t, cs, "plan_change", tc.args)
		if !isErr || !strings.Contains(text, tc.want) {
			t.Errorf("%s: err=%v text=%s; want substring %q", tc.name, isErr, text, tc.want)
		}
	}
	if calls := fp.snapshotCalls(); len(calls) != 0 {
		t.Fatalf("rejected plan_change requests must not reach the panel: %v", calls)
	}
	if h := fp.snapshotWriteHeaders(); len(h) != 0 {
		t.Fatalf("rejected plans must not send writes: %v", h)
	}
}

func TestConfirmChangeValidationAndDigest(t *testing.T) {
	fp := newFakePanel(t)
	cs := newTestSession(t, fp)
	if got := fp.currentClientStatus(); got != "active" {
		t.Fatalf("setup status = %s", got)
	}

	// Missing fields.
	_, isErr, text := callToolJSON(t, cs, "confirm_change", map[string]any{"operation_id": "", "confirm_token": ""})
	if !isErr || !strings.Contains(text, "required") {
		t.Fatalf("missing fields should fail, got err=%v text=%s", isErr, text)
	}

	// Unknown plan.
	_, isErr, text = callToolJSON(t, cs, "confirm_change", map[string]any{"operation_id": "chg_missing", "confirm_token": "x"})
	if !isErr || !strings.Contains(text, "invalid") {
		t.Fatalf("unknown plan should fail, got err=%v text=%s", isErr, text)
	}

	// Claimed operation/id mismatch invalidates the plan without writing.
	plan, isErr, text := callToolJSON(t, cs, "plan_change", map[string]any{"operation": "client.suspend", "id": 123})
	if isErr {
		t.Fatalf("plan_change failed: %s", text)
	}
	_, isErr, text = callToolJSON(t, cs, "confirm_change", map[string]any{
		"operation_id": plan["operation_id"], "confirm_token": plan["confirm_token"],
		"operation": "client.restore",
	})
	if !isErr || !strings.Contains(text, "operation does not match") {
		t.Fatalf("operation mismatch should fail, got err=%v text=%s", isErr, text)
	}
	if _, isErr, _ = callToolJSON(t, cs, "confirm_change", map[string]any{
		"operation_id": plan["operation_id"], "confirm_token": plan["confirm_token"],
	}); !isErr {
		t.Fatal("plan should be invalidated after argument mismatch")
	}

	plan, isErr, text = callToolJSON(t, cs, "plan_change", map[string]any{"operation": "client.suspend", "id": 123})
	if isErr {
		t.Fatalf("plan_change failed: %s", text)
	}
	_, isErr, text = callToolJSON(t, cs, "confirm_change", map[string]any{
		"operation_id": plan["operation_id"], "confirm_token": plan["confirm_token"], "id": 999,
	})
	if !isErr || !strings.Contains(text, "id does not match") {
		t.Fatalf("id mismatch should fail, got err=%v text=%s", isErr, text)
	}
	if h := fp.snapshotWriteHeaders(); len(h) != 0 {
		t.Fatalf("digest failures must not write: %v", h)
	}
	if got := fp.currentClientStatus(); got != "active" {
		t.Fatalf("digest failures changed state: %s", got)
	}
}

func TestChangeStoreExpiry(t *testing.T) {
	base := time.Now()
	store := newChangeStore()
	store.now = func() time.Time { return base }

	if _, ok := operation.ByID("client.restore"); !ok {
		t.Fatal("client.restore missing from catalog")
	}

	expired := &pendingChange{
		PlanID:       "chg_expired",
		OperationID:  "client.restore",
		TargetID:     7,
		Method:       "POST",
		Path:         "/api/v1/clients/7/restore",
		InspectPath:  "/api/v1/clients/7",
		Digest:       changeDigest("client.restore", "POST", "/api/v1/clients/7/restore", "/api/v1/clients/7", 7),
		ConfirmToken: "tok",
		CreatedAt:    base,
		ExpiresAt:    base.Add(changePlanTTL),
	}
	store.put(expired)
	if _, err := store.consume("chg_expired", "tok", "", 0); err != nil {
		t.Fatalf("fresh plan should consume: %v", err)
	}

	store.put(expired)
	store.now = func() time.Time { return base.Add(changePlanTTL + time.Second) }
	if _, err := store.consume("chg_expired", "tok", "", 0); err == nil || !strings.Contains(err.Error(), "expired") {
		t.Fatalf("expired plan should fail, got %v", err)
	}
	// Expired plan is removed.
	store.mu.Lock()
	_, left := store.plans["chg_expired"]
	store.mu.Unlock()
	if left {
		t.Fatal("expired plan should be removed from store")
	}
}

func TestChangeStoreBadTokenKeepsPlan(t *testing.T) {
	store := newChangeStore()
	store.now = func() time.Time { return time.Now() }
	digest := changeDigest("client.suspend", "POST", "/api/v1/clients/5/suspend", "/api/v1/clients/5", 5)
	p := &pendingChange{
		PlanID:       "chg_ok",
		OperationID:  "client.suspend",
		TargetID:     5,
		Method:       "POST",
		Path:         "/api/v1/clients/5/suspend",
		InspectPath:  "/api/v1/clients/5",
		Digest:       digest,
		ConfirmToken: "right-token",
		CreatedAt:    time.Now(),
		ExpiresAt:    time.Now().Add(changePlanTTL),
	}
	store.put(p)
	if _, err := store.consume("chg_ok", "wrong-token", "", 0); err == nil || !strings.Contains(err.Error(), "mismatch") {
		t.Fatalf("bad token should be rejected, got %v", err)
	}
	if _, err := store.consume("chg_ok", "right-token", "client.suspend", 5); err != nil {
		t.Fatalf("plan should remain valid after bad token: %v", err)
	}
}
