package middleware

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/qist/tervion/internal/api/response"
	"github.com/qist/tervion/internal/operation"
	"github.com/qist/tervion/internal/service/mcpapproval"
)

const (
	ctxAPITokenOperationAllowlist = "api_token_operation_allowlist"
	ctxAPITokenUnrestrictedWrites = "api_token_unrestricted_writes"
	ctxMCPApprovalID              = "mcp_approval_id"
)

// mcpApprovalValidator validates a one-time B-grade approval code against the
// concrete request (operation, target, recomputed digest) and consumes it.
// Wired from the router with the mcpapproval service.
var mcpApprovalValidator func(ctx context.Context, code, operationID string, targetID int64, digest string) (int64, error)

// SetMCPApprovalValidator wires the approval validator used to enforce
// B-grade out-of-band approval for API-token writes.
func SetMCPApprovalValidator(fn func(ctx context.Context, code, operationID string, targetID int64, digest string) (int64, error)) {
	mcpApprovalValidator = fn
}

// apiTokenOperationAllowlist returns the allowlist injected by AuthRequired
// for API-token principals. ok is false for non-API-token (JWT/ticket) callers,
// which are outside this guard's scope.
func apiTokenOperationAllowlist(c *gin.Context) ([]string, bool) {
	v, ok := c.Get(ctxAPITokenOperationAllowlist)
	if !ok {
		return nil, false
	}
	list, _ := v.([]string)
	return list, true
}

// apiTokenUnrestrictedWrites returns the explicit opt-in flag injected by
// AuthRequired for API-token principals. Missing or false is fail-closed.
func apiTokenUnrestrictedWrites(c *gin.Context) bool {
	v, ok := c.Get(ctxAPITokenUnrestrictedWrites)
	if !ok {
		return false
	}
	flag, _ := v.(bool)
	return flag
}

// TokenOperationGuard enforces the API token's operation_allowlist on the
// panel API so a scoped write token cannot bypass the MCP write tools and
// call C-grade endpoints directly.
//
// Semantics:
//   - Non-API-token callers (admin JWT, tickets) pass untouched.
//   - Safe methods (GET/HEAD/OPTIONS) are governed by scope in AuthRequired.
//   - Write requests from API tokens are fail-closed. A write token with an
//     empty allowlist may not write anything unless it was explicitly created
//     with unrestricted_writes=true (which permits all writes, still subject
//     to the token's RBAC role).
//   - API tokens with a non-empty allowlist and unrestricted_writes=false may
//     only call writes that match an explicitly registered Operation Catalog
//     A/B operation contained in the allowlist. Any other write (including
//     C-grade paths) is rejected with 403 API_TOKEN_OPERATION_DENIED before
//     reaching the handler.
//   - X-Tervion-MCP-Operation-ID, when supplied for a matched catalog write
//     operation, must equal the matched operation ID (otherwise 403
//     API_TOKEN_OPERATION_MISMATCH).
//   - Once a request matches a registered A/B write operation, its operation ID
//     is stored as "mcp_operation_id" before the allowlist/header checks, so
//     AuditWrites attributes both successful and denied writes to that operation.
func TokenOperationGuard() gin.HandlerFunc {
	return func(c *gin.Context) {
		allowlist, isAPIToken := apiTokenOperationAllowlist(c)
		if !isAPIToken {
			c.Next()
			return
		}
		switch c.Request.Method {
		case http.MethodGet, http.MethodHead, http.MethodOptions:
			c.Next()
			return
		}
		op, matched := operation.MatchWrite(c.Request.Method, c.Request.URL.Path)
		if apiTokenUnrestrictedWrites(c) {
			// Unrestricted tokens may write beyond the catalog (still RBAC-
			// capped), but B-grade catalog writes always need an approval.
			if matched && operation.IsWriteOperation(op.ID) {
				c.Set("mcp_operation_id", op.ID)
				if op.Grade == operation.GradeB && !enforceBGradeApproval(c, op) {
					return
				}
				if !verifyOperationHeader(c, op.ID) {
					return
				}
			}
			c.Next()
			return
		}
		if !matched || !operation.IsWriteOperation(op.ID) {
			response.Forbidden(c, "API_TOKEN_OPERATION_DENIED",
				"api token operation_allowlist does not permit this write endpoint")
			c.Abort()
			return
		}
		c.Set("mcp_operation_id", op.ID)
		// B-grade writes always require an out-of-band administrator approval,
		// regardless of unrestricted_writes: the approval record (one-time,
		// digest-bound) is the security boundary, elicitation is only UX.
		if op.Grade == operation.GradeB && !enforceBGradeApproval(c, op) {
			return
		}
		if len(allowlist) == 0 {
			response.Forbidden(c, "API_TOKEN_OPERATION_DENIED",
				"api token has no operation_allowlist; writes are denied unless unrestricted_writes is explicitly enabled")
			c.Abort()
			return
		}
		if !operationAllowlistContains(allowlist, op.ID) {
			response.Forbidden(c, "API_TOKEN_OPERATION_DENIED",
				"api token operation_allowlist does not include "+op.ID)
			c.Abort()
			return
		}
		if !verifyOperationHeader(c, op.ID) {
			return
		}
		c.Next()
	}
}

// approvalCodeHeader carries the one-time administrator approval code for
// B-grade writes.
const approvalCodeHeader = "X-Tervion-MCP-Approval-Code"

// enforceBGradeApproval validates the mandatory approval code for a B-grade
// write: the code must exist, be unused/unexpired, and match the operation,
// target and the digest recomputed from the actual request (method, path,
// body). The approval ID is stored for audit attribution. Aborts with 403 on
// any failure.
func enforceBGradeApproval(c *gin.Context, op operation.Operation) bool {
	code := strings.TrimSpace(c.GetHeader(approvalCodeHeader))
	if code == "" {
		response.Forbidden(c, "API_TOKEN_APPROVAL_REQUIRED",
			"B-grade write operations require an administrator approval code in the "+approvalCodeHeader+" header")
		c.Abort()
		return false
	}
	if mcpApprovalValidator == nil {
		response.Forbidden(c, "API_TOKEN_APPROVAL_REQUIRED",
			"approval validation is not configured; B-grade writes are denied")
		c.Abort()
		return false
	}
	raw := requestBodyForDigest(c)
	target := operation.TargetIDFromPath(op, c.Request.URL.Path)
	digest := operation.RequestDigest(op, c.Request.URL.Path, raw, target)
	approvalID, err := mcpApprovalValidator(c.Request.Context(), code, op.ID, target, digest)
	if err != nil {
		apiCode := "API_TOKEN_APPROVAL_INVALID"
		switch {
		case errors.Is(err, mcpapproval.ErrUsed):
			apiCode = "API_TOKEN_APPROVAL_USED"
		case errors.Is(err, mcpapproval.ErrExpired):
			apiCode = "API_TOKEN_APPROVAL_EXPIRED"
		case errors.Is(err, mcpapproval.ErrMismatch):
			apiCode = "API_TOKEN_APPROVAL_DIGEST_MISMATCH"
		}
		response.Forbidden(c, apiCode, err.Error())
		c.Abort()
		return false
	}
	c.Set(ctxMCPApprovalID, approvalID)
	return true
}

// requestBodyForDigest reads the full request body (up to 1 MiB) for digest
// computation and restores it so the downstream handler can bind it.
func requestBodyForDigest(c *gin.Context) string {
	if c.Request.Body == nil {
		return ""
	}
	raw, _ := io.ReadAll(io.LimitReader(c.Request.Body, 1<<20))
	if c.Request.Body != nil {
		_ = c.Request.Body.Close()
	}
	if len(raw) > 0 {
		c.Request.Body = io.NopCloser(bytes.NewReader(raw))
	} else {
		c.Request.Body = http.NoBody
	}
	return string(raw)
}

// verifyOperationHeader rejects a forged X-Tervion-MCP-Operation-ID header
// for a matched catalog write operation. An empty header is allowed.
func verifyOperationHeader(c *gin.Context, opID string) bool {
	claimed := strings.TrimSpace(c.GetHeader("X-Tervion-MCP-Operation-ID"))
	if claimed == "" || claimed == opID {
		return true
	}
	response.Forbidden(c, "API_TOKEN_OPERATION_MISMATCH",
		"X-Tervion-MCP-Operation-ID does not match the requested operation")
	c.Abort()
	return false
}

// attributeMatchedWriteOperation records the matched Operation Catalog write
// operation on the context, mirroring TokenOperationGuard. It is used when an
// authenticated API token is rejected before the guard runs (read-only write),
// so the attempted write is still attributed in the audit log.
func attributeMatchedWriteOperation(c *gin.Context) {
	op, matched := operation.MatchWrite(c.Request.Method, c.Request.URL.Path)
	if matched && operation.IsWriteOperation(op.ID) {
		c.Set("mcp_operation_id", op.ID)
	}
}

func operationAllowlistContains(allowlist []string, id string) bool {
	for _, allowed := range allowlist {
		if allowed == id {
			return true
		}
	}
	return false
}
