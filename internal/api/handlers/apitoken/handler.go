// Package apitoken exposes self-service API token management endpoints.
package apitoken

import (
	"errors"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/qist/tervion/internal/api/response"
	"github.com/qist/tervion/internal/service/apitoken"
	"github.com/qist/tervion/internal/service/audit"
)

// Handler handles API token HTTP requests.
type Handler struct {
	svc *apitoken.Service
}

// NewHandler creates a new API token handler.
func NewHandler(svc *apitoken.Service) *Handler {
	return &Handler{svc: svc}
}

// List handles GET /api/v1/auth/api-tokens (caller's own tokens).
func (h *Handler) List(c *gin.Context) {
	tokens, err := h.svc.List(c.Request.Context(), c.GetInt64("user_id"))
	if err != nil {
		response.InternalError(c, "LIST_API_TOKENS_FAILED", err.Error())
		return
	}
	response.OK(c, gin.H{"items": tokens, "total": len(tokens)})
}

// Create handles POST /api/v1/auth/api-tokens. The plaintext token is returned
// exactly once; only its SHA-256 hash is stored.
func (h *Handler) Create(c *gin.Context) {
	var req apitoken.CreateInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "INVALID_REQUEST", err.Error())
		return
	}
	userID := c.GetInt64("user_id")
	created, err := h.svc.Create(c.Request.Context(), userID, c.GetString("role"), req)
	if err != nil {
		switch {
		case errors.Is(err, apitoken.ErrForbidden):
			response.Forbidden(c, "FORBIDDEN", err.Error())
		case errors.Is(err, apitoken.ErrInvalidInput):
			response.BadRequest(c, "INVALID_REQUEST", err.Error())
		default:
			response.InternalError(c, "CREATE_API_TOKEN_FAILED", err.Error())
		}
		return
	}

	audit.Record(audit.Event{
		Category: "auth", EventType: "api_token_create", UserID: userID,
		RemoteIP: c.ClientIP(), Result: "success",
		Metadata: map[string]any{
			"token_id":            created.Token.ID,
			"name":                created.Token.Name,
			"role":                created.Token.Role,
			"scope":               created.Token.Scope,
			"operation_allowlist": []string(created.Token.OperationAllowlist),
			"unrestricted_writes": created.Token.UnrestrictedWrites,
		},
	})
	c.Header("Cache-Control", "no-store")
	response.Created(c, gin.H{
		"token":     created.Token,
		"plaintext": created.Plaintext,
		"warning":   "save this token now; it will not be shown again",
	})
}

// Revoke handles DELETE /api/v1/auth/api-tokens/:id (own tokens only).
func (h *Handler) Revoke(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "INVALID_ID", "invalid token id")
		return
	}
	userID := c.GetInt64("user_id")
	if err := h.svc.Revoke(c.Request.Context(), userID, id); err != nil {
		if errors.Is(err, apitoken.ErrNotFound) {
			response.NotFound(c, "API_TOKEN_NOT_FOUND", "api token not found")
			return
		}
		response.InternalError(c, "REVOKE_API_TOKEN_FAILED", err.Error())
		return
	}
	audit.Record(audit.Event{
		Category: "auth", EventType: "api_token_revoke", UserID: userID,
		RemoteIP: c.ClientIP(), Result: "success",
		Metadata: map[string]any{"token_id": id},
	})
	response.OK(c, gin.H{"id": id, "revoked": true})
}
