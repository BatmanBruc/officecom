package service_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"

	"officecom/backend/internal/domain"
	"officecom/backend/internal/service"
)

func TestTokenCleanerRemovesExpiredTokens(t *testing.T) {
	env := newUserTestEnv(t)
	cleaner := service.NewTokenCleaner(env.refresh, env.resets, time.Hour, nil)

	now := time.Now().UTC()
	expiredRefresh := &domain.RefreshToken{
		ID:        uuid.New(),
		UserID:    uuid.New(),
		TokenHash: "expired-refresh",
		ExpiresAt: now.Add(-time.Hour),
	}
	activeRefresh := &domain.RefreshToken{
		ID:        uuid.New(),
		UserID:    uuid.New(),
		TokenHash: "active-refresh",
		ExpiresAt: now.Add(time.Hour),
	}
	if err := env.refresh.Create(context.Background(), expiredRefresh); err != nil {
		t.Fatalf("seed expired refresh: %v", err)
	}
	if err := env.refresh.Create(context.Background(), activeRefresh); err != nil {
		t.Fatalf("seed active refresh: %v", err)
	}

	expiredReset := &domain.PasswordResetToken{
		ID:        uuid.New(),
		UserID:    uuid.New(),
		TokenHash: "expired-reset",
		ExpiresAt: now.Add(-time.Hour),
	}
	activeReset := &domain.PasswordResetToken{
		ID:        uuid.New(),
		UserID:    uuid.New(),
		TokenHash: "active-reset",
		ExpiresAt: now.Add(time.Hour),
	}
	if err := env.resets.Create(context.Background(), expiredReset); err != nil {
		t.Fatalf("seed expired reset: %v", err)
	}
	if err := env.resets.Create(context.Background(), activeReset); err != nil {
		t.Fatalf("seed active reset: %v", err)
	}

	refreshDeleted, resetDeleted, err := cleaner.Cleanup(context.Background())
	if err != nil {
		t.Fatalf("cleanup: %v", err)
	}
	if refreshDeleted != 1 || resetDeleted != 1 {
		t.Fatalf("deleted = %d/%d, want 1/1", refreshDeleted, resetDeleted)
	}
	if _, exists := env.refresh.tokens["expired-refresh"]; exists {
		t.Fatal("expired refresh token still exists")
	}
	if _, exists := env.refresh.tokens["active-refresh"]; !exists {
		t.Fatal("active refresh token was removed")
	}
	if _, exists := env.resets.tokens["expired-reset"]; exists {
		t.Fatal("expired reset token still exists")
	}
	if _, exists := env.resets.tokens["active-reset"]; !exists {
		t.Fatal("active reset token was removed")
	}
}
