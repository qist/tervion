package repository

import (
	"context"
	"time"

	"gorm.io/gorm"

	"github.com/qist/tervion/internal/model/entity"
)

// APITokenRepository handles api_tokens table operations.
type APITokenRepository struct {
	db *gorm.DB
}

// NewAPITokenRepository creates a new APITokenRepository.
func NewAPITokenRepository(db *gorm.DB) *APITokenRepository {
	return &APITokenRepository{db: db}
}

// Create inserts a new API token row.
func (r *APITokenRepository) Create(ctx context.Context, token *entity.APIToken) error {
	return r.db.WithContext(ctx).Create(token).Error
}

// GetByHash looks up a token by its SHA-256 hash.
func (r *APITokenRepository) GetByHash(ctx context.Context, hash string) (*entity.APIToken, error) {
	var token entity.APIToken
	if err := r.db.WithContext(ctx).Where("token_hash = ?", hash).First(&token).Error; err != nil {
		return nil, err
	}
	return &token, nil
}

// GetByID looks up a token by primary key.
func (r *APITokenRepository) GetByID(ctx context.Context, id int64) (*entity.APIToken, error) {
	var token entity.APIToken
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&token).Error; err != nil {
		return nil, err
	}
	return &token, nil
}

// GetUserByID loads the token owner for authentication checks.
func (r *APITokenRepository) GetUserByID(ctx context.Context, id int64) (*entity.User, error) {
	var user entity.User
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

// ListByUser returns all tokens owned by a user, newest first.
func (r *APITokenRepository) ListByUser(ctx context.Context, userID int64) ([]entity.APIToken, error) {
	var tokens []entity.APIToken
	err := r.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Order("id DESC").
		Find(&tokens).Error
	return tokens, err
}

// Revoke marks a token revoked (idempotent: keeps the first revoked_at).
func (r *APITokenRepository) Revoke(ctx context.Context, id int64, at time.Time) error {
	return r.db.WithContext(ctx).Model(&entity.APIToken{}).
		Where("id = ? AND revoked_at IS NULL", id).
		UpdateColumn("revoked_at", at).Error
}

// TouchLastUsed updates last_used_at for a token.
func (r *APITokenRepository) TouchLastUsed(ctx context.Context, id int64, at time.Time) error {
	return r.db.WithContext(ctx).Model(&entity.APIToken{}).
		Where("id = ?", id).
		UpdateColumn("last_used_at", at).Error
}
