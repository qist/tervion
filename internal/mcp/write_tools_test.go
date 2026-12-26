package mcp

import (
	"context"
	"encoding/json"
	"strings"
	"sync"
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

// fakeElicitor records every confirmation prompt the server sends to the
// client and replies with the configured action/checkbox state, simulating
// the human user interacting with the MCP client UI.
type fakeElicitor struct {
	mu      sync.Mutex
	prompts []*sdk.ElicitRequest
	action  string
	confirm bool
}

func newFakeElicitor() *fakeElicitor {
	return &fakeElicitor{action: "accept", confirm: true}
}

func (f *fakeElicitor) set(action string, confirm bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.action = action
	f.confirm = confirm
}

func (f *fakeElicitor) handler(_ context.Context, req *sdk.ElicitRequest) (*sdk.ElicitResult, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.prompts = append(f.prompts, req)
	content := map[string]any{}
	if f.action == "accept" {
		content["confirm"] = f.confirm
	}
	return &sdk.ElicitResult{Action: f.action, Content: content}, nil
}

func (f *fakeElicitor) snapshot() []*sdk.ElicitRequest {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([]*sdk.ElicitRequest, len(f.prompts))
	copy(out, f.prompts)
	return out
}

func TestPlanAndConfirmChange(t *testing.T) {
	fp := newFakePanel(t)
	el := newFakeElicitor()
	cs := newTestSessionWithElicitation(t, fp, el.handler, "")

	plan, isErr, text := callToolJSON(t, cs, "plan_change", map[string]any{"operation": "client.suspend", "id": 123})
	if isErr {
		t.Fatalf("plan_change failed: %s", text)
	}
	if plan["status"] != "planned" || plan["operation"] != "client.suspend" || plan["risk"] != "A" {
		t.Fatalf("unexpected plan preview: %+v", plan)
	}
	opID, _ := plan["operation_id"].(string)
	digest, _ := plan["digest"].(string)
	if !strings.HasPrefix(opID, "chg_") || digest == "" {
		t.Fatalf("plan handles missing: %+v", plan)
	}
	if _, has := plan["confirm_token"]; has || strings.Contains(text, "confirm_token") {
		t.Fatalf("plan_change must not expose a confirm token to the model: %s", text)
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
	if prompts := el.snapshot(); len(prompts) != 0 {
		t.Fatalf("plan_change must not prompt for confirmation yet, got %d prompts", len(prompts))
	}

	// Confirming requires the user to accept the client-side elicitation form.
	applied, isErr, text := callToolJSON(t, cs, "confirm_change", map[string]any{
		"operation_id": opID, "operation": "client.suspend", "id": 123,
	})
	if isErr {
		t.Fatalf("confirm_change failed: %s", text)
	}
	if applied["status"] != "applied" || applied["operation"] != "client.suspend" || applied["digest"] != digest {
		t.Fatalf("unexpected confirm result: %+v", applied)
	}
	after, _ := applied["after"].(map[string]any)
	if after["status"] != "suspended" {
		t.Fatalf("after state mismatch: %+v", after)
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
	prompts := el.snapshot()
	if len(prompts) != 1 {
		t.Fatalf("expected exactly one user confirmation prompt, got %d", len(prompts))
	}
	if msg := prompts[0].Params.Message; !strings.Contains(msg, "client.suspend") || !strings.Contains(msg, "#123") || !strings.Contains(msg, "Suspend client") {
		t.Fatalf("confirmation prompt must describe the operation and target, got %q", msg)
	}
	if prompts[0].Params.RequestedSchema == nil {
		t.Fatal("confirmation prompt must request the confirm checkbox schema")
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

	// The plan is one-time: replaying the confirm must fail with no new prompt/write.
	_, isErr, text = callToolJSON(t, cs, "confirm_change", map[string]any{
		"operation_id": opID, "operation": "client.suspend", "id": 123,
	})
	if !isErr || !strings.Contains(text, "already used") {
		t.Fatalf("replay should fail, got err=%v text=%s", isErr, text)
	}
	if got := fp.snapshotWriteHeaders(); len(got) != 1 {
		t.Fatalf("replay must not send another write: %v", got)
	}
	if prompts := el.snapshot(); len(prompts) != 1 {
		t.Fatalf("replay must not prompt the user again, got %d prompts", len(prompts))
	}

	// Restore round-trip via a fresh plan.
	plan, isErr, text = callToolJSON(t, cs, "plan_change", map[string]any{"operation": "client.restore", "id": 123})
	if isErr {
		t.Fatalf("plan_change(restore) failed: %s", text)
	}
	applied, isErr, text = callToolJSON(t, cs, "confirm_change", map[string]any{
		"operation_id": plan["operation_id"],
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
	if prompts := el.snapshot(); len(prompts) != 2 {
		t.Fatalf("restore should add one user confirmation prompt, got %d total", len(prompts))
	}
}

func TestConfirmChangeWithoutElicitationFailsClosed(t *testing.T) {
	for _, tc := range []struct {
		name            string
		protocolVersion string
	}{
		{"newest protocol", ""},
		{"legacy protocol", "2025-11-25"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fp := newFakePanel(t)
			// nil ElicitationHandler: client does not advertise elicitation capability.
			var sopts *sdk.ClientSessionOptions
			if tc.protocolVersion != "" {
				sopts = &sdk.ClientSessionOptions{ProtocolVersion: tc.protocolVersion}
			}
			cs := newTestSessionWithClientOptions(t, fp, nil, sopts)

			plan, isErr, text := callToolJSON(t, cs, "plan_change", map[string]any{"operation": "client.suspend", "id": 123})
			if isErr {
				t.Fatalf("plan_change failed: %s", text)
			}
			_, isErr, text = callToolJSON(t, cs, "confirm_change", map[string]any{"operation_id": plan["operation_id"]})
			if !isErr || !strings.Contains(text, "elicitation") {
				t.Fatalf("confirm without elicitation should fail closed, got err=%v text=%s", isErr, text)
			}
			if got := fp.currentClientStatus(); got != "active" {
				t.Fatalf("state changed without user confirmation: %s", got)
			}
			if headers := fp.snapshotWriteHeaders(); len(headers) != 0 {
				t.Fatalf("write sent without user confirmation: %v", headers)
			}
		})
	}
}

func TestConfirmChangeDeclineAndUnchecked(t *testing.T) {
	cases := []struct {
		name       string
		action     string
		confirm    bool
		wantInText string
	}{
		{"declined", "decline", false, "did not confirm"},
		{"cancelled", "cancel", false, "did not confirm"},
		{"checkbox unchecked", "accept", false, "confirm checkbox was not ticked"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fp := newFakePanel(t)
			el := newFakeElicitor()
			cs := newTestSessionWithElicitation(t, fp, el.handler, "")

			plan, isErr, text := callToolJSON(t, cs, "plan_change", map[string]any{"operation": "client.suspend", "id": 123})
			if isErr {
				t.Fatalf("plan_change failed: %s", text)
			}
			el.set(tc.action, tc.confirm)
			_, isErr, text = callToolJSON(t, cs, "confirm_change", map[string]any{"operation_id": plan["operation_id"]})
			if !isErr || !strings.Contains(text, tc.wantInText) {
				t.Fatalf("confirm should be refused, got err=%v text=%s (want %q)", isErr, text, tc.wantInText)
			}
			if got := fp.currentClientStatus(); got != "active" {
				t.Fatalf("state changed after refused confirmation: %s", got)
			}
			if headers := fp.snapshotWriteHeaders(); len(headers) != 0 {
				t.Fatalf("write sent after refused confirmation: %v", headers)
			}
			if prompts := el.snapshot(); len(prompts) != 1 {
				t.Fatalf("expected one prompt, got %d", len(prompts))
			}

			// A refused confirmation invalidates the plan, so replaying it
			// cannot reach the user prompt again; a fresh plan is required.
			el.set("accept", true)
			_, isErr, text = callToolJSON(t, cs, "confirm_change", map[string]any{"operation_id": plan["operation_id"]})
			if !isErr || !strings.Contains(text, "already used") {
				t.Fatalf("refused plan should be invalidated, got err=%v text=%s", isErr, text)
			}
			if prompts := el.snapshot(); len(prompts) != 1 {
				t.Fatalf("invalidated plan must not prompt again, got %d prompts", len(prompts))
			}
			if headers := fp.snapshotWriteHeaders(); len(headers) != 0 {
				t.Fatalf("replayed refused plan sent a write: %v", headers)
			}
		})
	}
}

func TestConfirmChangeLegacyProtocolElicitation(t *testing.T) {
	fp := newFakePanel(t)
	el := newFakeElicitor()
	// 2025-11-25 uses the direct server->client elicitation request path
	// (pre multi-round-trip), verifying the schema works on both transports.
	cs := newTestSessionWithElicitation(t, fp, el.handler, "2025-11-25")

	plan, isErr, text := callToolJSON(t, cs, "plan_change", map[string]any{"operation": "client.suspend", "id": 123})
	if isErr {
		t.Fatalf("plan_change failed: %s", text)
	}
	applied, isErr, text := callToolJSON(t, cs, "confirm_change", map[string]any{"operation_id": plan["operation_id"]})
	if isErr {
		t.Fatalf("confirm_change on legacy protocol failed: %s", text)
	}
	if applied["status"] != "applied" || applied["operation"] != "client.suspend" {
		t.Fatalf("unexpected result: %+v", applied)
	}
	if prompts := el.snapshot(); len(prompts) != 1 {
		t.Fatalf("expected one prompt on legacy protocol, got %d", len(prompts))
	}
	if got := fp.currentClientStatus(); got != "suspended" {
		t.Fatalf("state = %s, want suspended", got)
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
	el := newFakeElicitor()
	cs := newTestSessionWithElicitation(t, fp, el.handler, "")
	if got := fp.currentClientStatus(); got != "active" {
		t.Fatalf("setup status = %s", got)
	}

	// Missing fields.
	_, isErr, text := callToolJSON(t, cs, "confirm_change", map[string]any{"operation_id": ""})
	if !isErr || !strings.Contains(text, "required") {
		t.Fatalf("missing fields should fail, got err=%v text=%s", isErr, text)
	}

	// Unknown plan.
	_, isErr, text = callToolJSON(t, cs, "confirm_change", map[string]any{"operation_id": "chg_missing"})
	if !isErr || !strings.Contains(text, "invalid") {
		t.Fatalf("unknown plan should fail, got err=%v text=%s", isErr, text)
	}

	// Claimed operation/id mismatch invalidates the plan before prompting the
	// user or writing anything.
	plan, isErr, text := callToolJSON(t, cs, "plan_change", map[string]any{"operation": "client.suspend", "id": 123})
	if isErr {
		t.Fatalf("plan_change failed: %s", text)
	}
	_, isErr, text = callToolJSON(t, cs, "confirm_change", map[string]any{
		"operation_id": plan["operation_id"], "operation": "client.restore",
	})
	if !isErr || !strings.Contains(text, "operation does not match") {
		t.Fatalf("operation mismatch should fail, got err=%v text=%s", isErr, text)
	}
	if _, isErr, _ = callToolJSON(t, cs, "confirm_change", map[string]any{
		"operation_id": plan["operation_id"],
	}); !isErr {
		t.Fatal("plan should be invalidated after argument mismatch")
	}

	plan, isErr, text = callToolJSON(t, cs, "plan_change", map[string]any{"operation": "client.suspend", "id": 123})
	if isErr {
		t.Fatalf("plan_change failed: %s", text)
	}
	_, isErr, text = callToolJSON(t, cs, "confirm_change", map[string]any{
		"operation_id": plan["operation_id"], "id": 999,
	})
	if !isErr || !strings.Contains(text, "id does not match") {
		t.Fatalf("id mismatch should fail, got err=%v text=%s", isErr, text)
	}
	if prompts := el.snapshot(); len(prompts) != 0 {
		t.Fatalf("rejected plans must not prompt the user, got %d prompts", len(prompts))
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
		PlanID:      "chg_expired",
		OperationID: "client.restore",
		TargetID:    7,
		Method:      "POST",
		Path:        "/api/v1/clients/7/restore",
		InspectPath: "/api/v1/clients/7",
		Digest:      changeDigest("client.restore", "POST", "/api/v1/clients/7/restore", "/api/v1/clients/7", 7),
		CreatedAt:   base,
		ExpiresAt:   base.Add(changePlanTTL),
	}
	store.put(expired)
	if _, err := store.peek("chg_expired", "", 0); err != nil {
		t.Fatalf("fresh plan should be peekable: %v", err)
	}
	if _, err := store.consume("chg_expired", "", 0); err != nil {
		t.Fatalf("fresh plan should consume: %v", err)
	}
	if _, err := store.consume("chg_expired", "", 0); err == nil {
		t.Fatal("consumed plan must be one-time")
	}

	store.put(expired)
	store.now = func() time.Time { return base.Add(changePlanTTL + time.Second) }
	if _, err := store.peek("chg_expired", "", 0); err == nil || !strings.Contains(err.Error(), "expired") {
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

func TestChangeStoreClaimsAndTamperInvalidatePlan(t *testing.T) {
	store := newChangeStore()
	digest := changeDigest("client.suspend", "POST", "/api/v1/clients/5/suspend", "/api/v1/clients/5", 5)
	newPlan := func() *pendingChange {
		return &pendingChange{
			PlanID:      "chg_ok",
			OperationID: "client.suspend",
			TargetID:    5,
			Method:      "POST",
			Path:        "/api/v1/clients/5/suspend",
			InspectPath: "/api/v1/clients/5",
			Digest:      digest,
			CreatedAt:   time.Now(),
			ExpiresAt:   time.Now().Add(changePlanTTL),
		}
	}

	// Mismatched claimed operation invalidates the plan.
	store.put(newPlan())
	if _, err := store.consume("chg_ok", "client.restore", 0); err == nil || !strings.Contains(err.Error(), "operation does not match") {
		t.Fatalf("bad claimed operation should be rejected, got %v", err)
	}
	if _, err := store.peek("chg_ok", "", 0); err == nil || !strings.Contains(err.Error(), "invalid") {
		t.Fatalf("mismatched claim should invalidate plan, got %v", err)
	}

	// Matching claims pass peek without consuming, then consume once.
	store.put(newPlan())
	if _, err := store.peek("chg_ok", "client.suspend", 5); err != nil {
		t.Fatalf("peek with matching claims: %v", err)
	}
	if _, err := store.consume("chg_ok", "client.suspend", 5); err != nil {
		t.Fatalf("consume with matching claims: %v", err)
	}

	// Tampered digest invalidates the plan without consuming it for a write.
	tampered := newPlan()
	tampered.Digest = "deadbeef"
	store.put(tampered)
	if _, err := store.consume("chg_ok", "", 0); err == nil || !strings.Contains(err.Error(), "integrity") {
		t.Fatalf("tampered digest should be rejected, got %v", err)
	}
	store.mu.Lock()
	_, left := store.plans["chg_ok"]
	store.mu.Unlock()
	if left {
		t.Fatal("tampered plan should be removed")
	}

	// discard removes a pending plan (used when the user declines).
	store.put(newPlan())
	store.discard("chg_ok")
	if _, err := store.peek("chg_ok", "", 0); err == nil {
		t.Fatal("discarded plan should not be usable")
	}
}
