package repository

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"officecom/backend/internal/domain"
)

type passwordResetTokenRepository struct {
	db *gorm.DB
}

func newPasswordResetTokenRepository(db *gorm.DB) *passwordResetTokenRepository {
	return &passwordResetTokenRepository{db: db}
}

func (r *passwordResetTokenRepository) Create(ctx context.Context, token *domain.PasswordResetToken) error {
	return wrapError("create password reset token", r.db.WithContext(ctx).Create(token).Error)
}

func (r *passwordResetTokenRepository) FindActiveByHash(ctx context.Context, tokenHash string) (*domain.PasswordResetToken, error) {
	var token domain.PasswordResetToken
	err := r.db.WithContext(ctx).
		Where("token_hash = ? AND used_at IS NULL AND expires_at > ?", tokenHash, time.Now().UTC()).
		First(&token).
		Error
	if err != nil {
		return nil, wrapError("find password reset token", err)
	}
	return &token, nil
}

func (r *passwordResetTokenRepository) MarkUsed(ctx context.Context, id uuid.UUID, at time.Time) error {
	result := r.db.WithContext(ctx).
		Model(&domain.PasswordResetToken{}).
		Where("id = ? AND used_at IS NULL", id).
		Update("used_at", at.UTC())
	if result.Error != nil {
		return wrapError("mark password reset token used", result.Error)
	}
	if result.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *passwordResetTokenRepository) InvalidateForUser(ctx context.Context, userID uuid.UUID, at time.Time) (int64, error) {
	result := r.db.WithContext(ctx).
		Model(&domain.PasswordResetToken{}).
		Where("user_id = ? AND used_at IS NULL", userID).
		Update("used_at", at.UTC())
	if result.Error != nil {
		return 0, wrapError("invalidate password reset tokens", result.Error)
	}
	return result.RowsAffected, nil
}

func (r *passwordResetTokenRepository) DeleteExpired(ctx context.Context, before time.Time) (int64, error) {
	result := r.db.WithContext(ctx).
		Where("expires_at < ?", before.UTC()).
		Delete(&domain.PasswordResetToken{})
	if result.Error != nil {
		return 0, wrapError("delete expired password reset tokens", result.Error)
	}
	return result.RowsAffected, nil
}
