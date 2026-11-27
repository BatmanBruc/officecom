package service

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"officecom/backend/internal/repository"
)

// TokenCleaner удаляет истёкшие refresh- и password-reset-токены.
type TokenCleaner struct {
	refreshTokens repository.RefreshTokenRepository
	resetTokens   repository.PasswordResetTokenRepository
	interval      time.Duration
	log           *slog.Logger
}

// NewTokenCleaner создаёт фоновый очиститель токенов.
func NewTokenCleaner(
	refreshTokens repository.RefreshTokenRepository,
	resetTokens repository.PasswordResetTokenRepository,
	interval time.Duration,
	log *slog.Logger,
) *TokenCleaner {
	if log == nil {
		log = slog.Default()
	}
	return &TokenCleaner{
		refreshTokens: refreshTokens,
		resetTokens:   resetTokens,
		interval:      interval,
		log:           log,
	}
}

// Cleanup удаляет токены, срок действия которых истёк до текущего момента.
func (c *TokenCleaner) Cleanup(ctx context.Context) (refreshDeleted, resetDeleted int64, err error) {
	now := time.Now().UTC()
	refreshDeleted, refreshErr := c.refreshTokens.DeleteExpired(ctx, now)
	resetDeleted, resetErr := c.resetTokens.DeleteExpired(ctx, now)
	return refreshDeleted, resetDeleted, errors.Join(refreshErr, resetErr)
}

// Run выполняет очистку сразу и затем с заданным интервалом до отмены ctx.
// Нулевой или отрицательный интервал отключает очистку.
func (c *TokenCleaner) Run(ctx context.Context) {
	if c.interval <= 0 {
		c.log.Info("token cleanup disabled")
		return
	}

	c.cleanupAndLog(ctx)
	ticker := time.NewTicker(c.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			c.log.Info("token cleanup stopped")
			return
		case <-ticker.C:
			c.cleanupAndLog(ctx)
		}
	}
}

func (c *TokenCleaner) cleanupAndLog(ctx context.Context) {
	refreshDeleted, resetDeleted, err := c.Cleanup(ctx)
	if err != nil {
		c.log.Warn("token cleanup failed", "error", err)
		return
	}
	if refreshDeleted > 0 || resetDeleted > 0 {
		c.log.Info(
			"expired tokens cleaned",
			"refresh_tokens", refreshDeleted,
			"password_reset_tokens", resetDeleted,
		)
	}
}
