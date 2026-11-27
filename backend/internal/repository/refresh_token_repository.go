package repository

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"officecom/backend/internal/domain"
)

type refreshTokenRepository struct {
	db *gorm.DB
}

func newRefreshTokenRepository(db *gorm.DB) *refreshTokenRepository {
	return &refreshTokenRepository{db: db}
}

func (r *refreshTokenRepository) Create(ctx context.Context, token *domain.RefreshToken) error {
	return wrapError("create refresh token", r.db.WithContext(ctx).Create(token).Error)
}

func (r *refreshTokenRepository) FindActiveByHash(ctx context.Context, tokenHash string) (*domain.RefreshToken, error) {
	var token domain.RefreshToken
	err := r.db.WithContext(ctx).
		Where("token_hash = ? AND revoked_at IS NULL AND expires_at > ?", tokenHash, time.Now().UTC()).
		First(&token).
		Error
	if err != nil {
		return nil, wrapError("find active refresh token", err)
	}
	return &token, nil
}

func (r *refreshTokenRepository) Revoke(ctx context.Context, id uuid.UUID, at time.Time) error {
	var token domain.RefreshToken
	if err := r.db.WithContext(ctx).First(&token, "id = ?", id).Error; err != nil {
		return wrapError("find refresh token for revoke", err)
	}
	if token.RevokedAt != nil {
		return nil
	}
	return wrapError("revoke refresh token", r.db.WithContext(ctx).
		Model(&token).
		Update("revoked_at", at.UTC()).
		Error)
}

func (r *refreshTokenRepository) RevokeAllForUser(ctx context.Context, userID uuid.UUID, at time.Time) (int64, error) {
	result := r.db.WithContext(ctx).
		Model(&domain.RefreshToken{}).
		Where("user_id = ? AND revoked_at IS NULL", userID).
		Update("revoked_at", at.UTC())
	if result.Error != nil {
		return 0, wrapError("revoke user refresh tokens", result.Error)
	}
	return result.RowsAffected, nil
}

func (r *refreshTokenRepository) DeleteExpired(ctx context.Context, before time.Time) (int64, error) {
	result := r.db.WithContext(ctx).
		Where("expires_at < ?", before.UTC()).
		Delete(&domain.RefreshToken{})
	if result.Error != nil {
		return 0, wrapError("delete expired refresh tokens", result.Error)
	}
	return result.RowsAffected, nil
}
