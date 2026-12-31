package mcpapproval

import (
	"errors"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/qist/tervion/internal/api/response"
	"github.com/qist/tervion/internal/service/mcpapproval"
)

// Handler exposes admin endpoints for MCP B-grade change approvals.
type Handler struct {
	svc *mcpapproval.Service
}

// NewHandler builds the approval handler.
func NewHandler(svc *mcpapproval.Service) *Handler {
	return &Handler{svc: svc}
}

// Create handles POST /api/v1/security/mcp-approvals. The plaintext code is
// returned exactly once; the approval is bound to operation + target + digest.
func (h *Handler) Create(c *gin.Context) {
	var input mcpapproval.CreateInput
	if err := c.ShouldBindJSON(&input); err != nil {
		response.BadRequest(c, "INVALID_REQUEST", err.Error())
		return
	}
	userID := c.GetInt64("user_id")
	created, err := h.svc.Create(c.Request.Context(), userID, input)
	if err != nil {
		if errors.Is(err, mcpapproval.ErrInvalidInput) {
			response.BadRequest(c, "INVALID_REQUEST", err.Error())
			return
		}
		response.InternalError(c, "CREATE_APPROVAL_FAILED", err.Error())
		return
	}
	response.Created(c, gin.H{
		"approval":  created.Approval,
		"plaintext": created.Plaintext,
		"warning":   created.Warning,
	})
}

// List handles GET /api/v1/security/mcp-approvals (the caller's own approvals).
func (h *Handler) List(c *gin.Context) {
	userID := c.GetInt64("user_id")
	rows, err := h.svc.List(c.Request.Context(), userID)
	if err != nil {
		response.InternalError(c, "LIST_APPROVALS_FAILED", err.Error())
		return
	}
	response.OK(c, gin.H{"items": rows})
}

// Revoke handles DELETE /api/v1/security/mcp-approvals/:id.
func (h *Handler) Revoke(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "INVALID_ID", "invalid approval id")
		return
	}
	userID := c.GetInt64("user_id")
	if err := h.svc.Revoke(c.Request.Context(), userID, id); err != nil {
		if errors.Is(err, mcpapproval.ErrNotFound) {
			response.NotFound(c, "APPROVAL_NOT_FOUND", "approval not found")
			return
		}
		response.InternalError(c, "REVOKE_APPROVAL_FAILED", err.Error())
		return
	}
	response.OK(c, gin.H{"message": "approval revoked"})
}
