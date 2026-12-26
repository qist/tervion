package entity

import "time"

// APIToken 是供自动化/MCP 使用的长期访问令牌。
//
// 安全约束：
//   - 明文只在创建时返回一次，数据库只存 SHA-256 哈希（TokenHash）；
//   - 令牌自身带 Role 上限与 Scope（read / write），实际权限取"令牌角色"与
//     "当前用户角色"中较低者 —— 用户被降权后旧令牌不会保留更高权限；
//   - 支持过期时间与吊销，吊销/过期立即生效（每次请求查库校验）。
type APIToken struct {
	ID          int64  `json:"id" gorm:"primaryKey;autoIncrement"`
	UserID      int64  `json:"user_id" gorm:"not null;index"`
	Name        string `json:"name" gorm:"size:100;not null"`
	TokenHash   string `json:"-" gorm:"size:64;uniqueIndex;not null"`
	TokenPrefix string `json:"token_prefix" gorm:"size:16;not null"`
	Role        string `json:"role" gorm:"size:32;not null;default:viewer"`
	Scope       string `json:"scope" gorm:"size:16;not null;default:read"`
	// OperationAllowlist restricts which A/B-grade write operations this write
	// token may call through the panel API (Operation Catalog IDs). Empty means
	// no write operation is allowed unless UnrestrictedWrites is explicitly set.
	OperationAllowlist StringList `json:"operation_allowlist" gorm:"type:longtext"`
	// UnrestrictedWrites is the explicit opt-in that permits all write
	// endpoints for a scope=write token without an allowlist. It defaults to
	// false so legacy tokens stay fail-closed for writes after migration.
	UnrestrictedWrites bool       `json:"unrestricted_writes" gorm:"not null;default:false"`
	ExpiresAt          *time.Time `json:"expires_at"`
	LastUsedAt         *time.Time `json:"last_used_at"`
	RevokedAt          *time.Time `json:"revoked_at"`
	CreatedAt          time.Time  `json:"created_at" gorm:"not null"`
	UpdatedAt          time.Time  `json:"updated_at" gorm:"not null"`
}

func (APIToken) TableName() string { return "api_tokens" }
