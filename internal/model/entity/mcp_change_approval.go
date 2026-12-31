package entity

import "time"

// MCPChangeApproval is a one-time, digest-bound approval code for B-grade
// MCP write operations. An administrator generates it in the panel after
// reviewing an AI-planned change (operation, target and argument digest);
// the write only succeeds when the MCP client presents the plaintext code,
// and the panel consumes it exactly once. Elicitation in the AI client is
// UX only — this record is the actual security boundary for B-grade writes.
type MCPChangeApproval struct {
	ID          int64      `json:"id" gorm:"primaryKey;autoIncrement"`
	OperationID string     `json:"operation_id" gorm:"size:64;not null;index"`
	TargetID    int64      `json:"target_id" gorm:"not null;default:0"`
	Digest      string     `json:"digest" gorm:"size:64;not null"`
	CodeHash    string     `json:"-" gorm:"size:64;uniqueIndex;not null"`
	CodePrefix  string     `json:"code_prefix" gorm:"size:16;not null"`
	Remark      string     `json:"remark" gorm:"size:200"`
	CreatedBy   int64      `json:"created_by" gorm:"not null;index"`
	ExpiresAt   time.Time  `json:"expires_at" gorm:"not null"`
	RevokedAt   *time.Time `json:"revoked_at"`
	UsedAt      *time.Time `json:"used_at"`
	CreatedAt   time.Time  `json:"created_at" gorm:"not null"`
	UpdatedAt   time.Time  `json:"updated_at" gorm:"not null"`
}

// TableName pins the table name for GORM.
func (MCPChangeApproval) TableName() string { return "mcp_change_approvals" }
