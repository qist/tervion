package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/qist/tervion/internal/api/response"
	"github.com/qist/tervion/internal/operation"
)

const ctxAPITokenOperationAllowlist = "api_token_operation_allowlist"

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

// TokenOperationGuard enforces the API token's operation_allowlist on the
// panel API so a scoped write token cannot bypass the MCP write tools and
// call C-grade endpoints directly.
//
// Semantics:
//   - Non-API-token callers (admin JWT, tickets) pass untouched.
//   - Safe methods (GET/HEAD/OPTIONS) are governed by scope in AuthRequired.
//   - API tokens without an allowlist keep the legacy scope=write behavior.
//   - API tokens with a non-empty allowlist may only call writes that match an
//     explicitly registered Operation Catalog A/B operation contained in the
//     allowlist. Any other write (including C-grade paths) is rejected with
//     403 API_TOKEN_OPERATION_DENIED before reaching the handler.
//   - X-Tervion-MCP-Operation-ID, when supplied, must equal the matched catalog
//     operation ID (otherwise 403 API_TOKEN_OPERATION_MISMATCH).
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
		if len(allowlist) == 0 {
			c.Next()
			return
		}
		op, matched := operation.MatchWrite(c.Request.Method, c.Request.URL.Path)
		if !matched || !operation.IsWriteOperation(op.ID) {
			response.Forbidden(c, "API_TOKEN_OPERATION_DENIED",
				"api token operation_allowlist does not permit this write endpoint")
			c.Abort()
			return
		}
		c.Set("mcp_operation_id", op.ID)
		if !operationAllowlistContains(allowlist, op.ID) {
			response.Forbidden(c, "API_TOKEN_OPERATION_DENIED",
				"api token operation_allowlist does not include "+op.ID)
			c.Abort()
			return
		}
		if claimed := strings.TrimSpace(c.GetHeader("X-Tervion-MCP-Operation-ID")); claimed != "" && claimed != op.ID {
			response.Forbidden(c, "API_TOKEN_OPERATION_MISMATCH",
				"X-Tervion-MCP-Operation-ID does not match the requested operation")
			c.Abort()
			return
		}
		c.Next()
	}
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
