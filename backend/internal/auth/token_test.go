package auth_test

import (
	"testing"
	"time"

	"github.com/google/uuid"

	"officecom/backend/internal/auth"
	"officecom/backend/internal/domain"
)

const testSecret = "test-secret-at-least-32-characters-long"

func testUser(role domain.Role) *domain.User {
	return &domain.User{
		ID:       uuid.New(),
		Role:     role,
		LastName: "Тестовый пользователь", FirstName: "Тестовый пользователь",
		Email:    "test@example.com",
		IsActive: true,
	}
}

func TestIssueAndParseAccess(t *testing.T) {
	manager := auth.NewManager(testSecret, time.Hour)
	user := testUser(domain.RoleManager)

	token, err := manager.IssueAccess(user)
	if err != nil {
		t.Fatalf("IssueAccess: %v", err)
	}

	claims, err := manager.ParseAccess(token)
	if err != nil {
		t.Fatalf("ParseAccess: %v", err)
	}
	if claims.UserID != user.ID {
		t.Fatalf("UserID = %s, want %s", claims.UserID, user.ID)
	}
	if claims.Role != domain.RoleManager {
		t.Fatalf("Role = %q, want %q", claims.Role, domain.RoleManager)
	}
	if claims.Email != user.Email {
		t.Fatalf("Email = %q, want %q", claims.Email, user.Email)
	}
}

func TestParseExpiredAccess(t *testing.T) {
	manager := auth.NewManager(testSecret, -time.Minute)
	token, err := manager.IssueAccess(testUser(domain.RoleClient))
	if err != nil {
		t.Fatalf("IssueAccess: %v", err)
	}

	if _, err := manager.ParseAccess(token); err == nil {
		t.Fatal("expired token must be rejected")
	}
}

func TestParseWrongSecret(t *testing.T) {
	issuer := auth.NewManager(testSecret, time.Hour)
	token, err := issuer.IssueAccess(testUser(domain.RoleAdmin))
	if err != nil {
		t.Fatalf("IssueAccess: %v", err)
	}

	verifier := auth.NewManager("another-secret-at-least-32-characters", time.Hour)
	if _, err := verifier.ParseAccess(token); err == nil {
		t.Fatal("token signed with another secret must be rejected")
	}
}

func TestIssueRejectsUnsupportedRole(t *testing.T) {
	manager := auth.NewManager(testSecret, time.Hour)
	user := testUser("owner")

	if _, err := manager.IssueAccess(user); err == nil {
		t.Fatal("unsupported role must be rejected")
	}
}

func TestParseEmptyToken(t *testing.T) {
	manager := auth.NewManager(testSecret, time.Hour)

	if _, err := manager.ParseAccess("   "); err == nil {
		t.Fatal("empty token must be rejected")
	}
}
