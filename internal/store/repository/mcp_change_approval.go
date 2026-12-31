package repository

import (
	"context"
	"time"

	"gorm.io/gorm"

	"github.com/qist/tervion/internal/model/entity"
)

// MCPChangeApprovalRepository handles mcp_change_approvals table operations.
type MCPChangeApprovalRepository struct {
	db *gorm.DB
}

// NewMCPChangeApprovalRepository creates a new repository.
func NewMCPChangeApprovalRepository(db *gorm.DB) *MCPChangeApprovalRepository {
	return &MCPChangeApprovalRepository{db: db}
}

// Create inserts a new approval row.
func (r *MCPChangeApprovalRepository) Create(ctx context.Context, approval *entity.MCPChangeApproval) error {
	return r.db.WithContext(ctx).Create(approval).Error
}

// GetByCodeHash looks up an approval by the SHA-256 hash of its plaintext code.
func (r *MCPChangeApprovalRepository) GetByCodeHash(ctx context.Context, hash string) (*entity.MCPChangeApproval, error) {
	var approval entity.MCPChangeApproval
	if err := r.db.WithContext(ctx).Where("code_hash = ?", hash).First(&approval).Error; err != nil {
		return nil, err
	}
	return &approval, nil
}

// GetByID looks up an approval by primary key.
func (r *MCPChangeApprovalRepository) GetByID(ctx context.Context, id int64) (*entity.MCPChangeApproval, error) {
	var approval entity.MCPChangeApproval
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&approval).Error; err != nil {
		return nil, err
	}
	return &approval, nil
}

// ListByUser returns the approvals created by a user, newest first.
func (r *MCPChangeApprovalRepository) ListByUser(ctx context.Context, userID int64) ([]entity.MCPChangeApproval, error) {
	var approvals []entity.MCPChangeApproval
	err := r.db.WithContext(ctx).
		Where("created_by = ?", userID).
		Order("id DESC").
		Limit(100).
		Find(&approvals).Error
	return approvals, err
}

// Consume marks an approval used, atomically: the update only succeeds while
// used_at is still NULL, so a code can never be applied twice under races.
func (r *MCPChangeApprovalRepository) Consume(ctx context.Context, id int64, at time.Time) error {
	res := r.db.WithContext(ctx).Model(&entity.MCPChangeApproval{}).
		Where("id = ? AND used_at IS NULL", id).
		UpdateColumn("used_at", at)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

// Revoke marks an approval revoked; only unused approvals can be revoked.
func (r *MCPChangeApprovalRepository) Revoke(ctx context.Context, id int64, at time.Time) error {
	return r.db.WithContext(ctx).Model(&entity.MCPChangeApproval{}).
		Where("id = ? AND used_at IS NULL AND revoked_at IS NULL", id).
		UpdateColumn("revoked_at", at).Error
}
