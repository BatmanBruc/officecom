package service_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"officecom/backend/internal/auth"
	"officecom/backend/internal/domain"
	"officecom/backend/internal/repository"
	"officecom/backend/internal/service"
)

type fakeRefreshTokenRepo struct {
	tokens map[string]*domain.RefreshToken
}

func newFakeRefreshTokenRepo() *fakeRefreshTokenRepo {
	return &fakeRefreshTokenRepo{tokens: make(map[string]*domain.RefreshToken)}
}

func (r *fakeRefreshTokenRepo) Create(_ context.Context, token *domain.RefreshToken) error {
	r.tokens[token.TokenHash] = token
	return nil
}

func (r *fakeRefreshTokenRepo) FindActiveByHash(_ context.Context, hash string) (*domain.RefreshToken, error) {
	token, exists := r.tokens[hash]
	if !exists || token.RevokedAt != nil || !token.ExpiresAt.After(time.Now()) {
		return nil, repository.ErrNotFound
	}
	return token, nil
}

func (r *fakeRefreshTokenRepo) Revoke(_ context.Context, id uuid.UUID, at time.Time) error {
	for _, token := range r.tokens {
		if token.ID == id {
			if token.RevokedAt == nil {
				token.RevokedAt = &at
			}
			return nil
		}
	}
	return repository.ErrNotFound
}

func (r *fakeRefreshTokenRepo) RevokeAllForUser(_ context.Context, userID uuid.UUID, at time.Time) (int64, error) {
	var count int64
	for _, token := range r.tokens {
		if token.UserID == userID && token.RevokedAt == nil {
			token.RevokedAt = &at
			count++
		}
	}
	return count, nil
}

func (r *fakeRefreshTokenRepo) DeleteExpired(_ context.Context, before time.Time) (int64, error) {
	var count int64
	for hash, token := range r.tokens {
		if token.ExpiresAt.Before(before) {
			delete(r.tokens, hash)
			count++
		}
	}
	return count, nil
}

type fakePasswordResetRepo struct {
	tokens map[string]*domain.PasswordResetToken
}

func newFakePasswordResetRepo() *fakePasswordResetRepo {
	return &fakePasswordResetRepo{tokens: make(map[string]*domain.PasswordResetToken)}
}

func (r *fakePasswordResetRepo) Create(_ context.Context, token *domain.PasswordResetToken) error {
	r.tokens[token.TokenHash] = token
	return nil
}

func (r *fakePasswordResetRepo) FindActiveByHash(_ context.Context, hash string) (*domain.PasswordResetToken, error) {
	token, exists := r.tokens[hash]
	if !exists || token.UsedAt != nil || !token.ExpiresAt.After(time.Now()) {
		return nil, repository.ErrNotFound
	}
	return token, nil
}

func (r *fakePasswordResetRepo) MarkUsed(_ context.Context, id uuid.UUID, at time.Time) error {
	for _, token := range r.tokens {
		if token.ID == id {
			if token.UsedAt == nil {
				token.UsedAt = &at
			}
			return nil
		}
	}
	return repository.ErrNotFound
}

func (r *fakePasswordResetRepo) InvalidateForUser(_ context.Context, userID uuid.UUID, at time.Time) (int64, error) {
	var count int64
	for _, token := range r.tokens {
		if token.UserID == userID && token.UsedAt == nil {
			token.UsedAt = &at
			count++
		}
	}
	return count, nil
}

func (r *fakePasswordResetRepo) DeleteExpired(_ context.Context, before time.Time) (int64, error) {
	var count int64
	for hash, token := range r.tokens {
		if token.ExpiresAt.Before(before) {
			delete(r.tokens, hash)
			count++
		}
	}
	return count, nil
}

type userTestEnv struct {
	svc          *service.UserService
	users        *fakeUserRepo
	refresh      *fakeRefreshTokenRepo
	resets       *fakePasswordResetRepo
	competencies *fakeCompetencyRepo
}

func newUserTestEnv(t *testing.T) *userTestEnv {
	t.Helper()

	users := newFakeUserRepo()
	refresh := newFakeRefreshTokenRepo()
	resets := newFakePasswordResetRepo()
	competencies := newFakeCompetencyRepo()
	tokens := auth.NewManager("user-service-test-secret-at-least-32", 15*time.Minute)
	svc := service.NewUserService(tokens, users, refresh, resets, competencies, 30*24*time.Hour, time.Hour)

	return &userTestEnv{
		svc:          svc,
		users:        users,
		refresh:      refresh,
		resets:       resets,
		competencies: competencies,
	}
}

func (e *userTestEnv) register(t *testing.T) *service.AuthSession {
	t.Helper()
	session, err := e.svc.Register(context.Background(), service.RegisterInput{
		LastName: "Клиент Иван", FirstName: "Клиент Иван",
		Email:    "ivan@example.com",
		Phone:    "+7 999 000-00-00",
		Password: "password123",
	}, service.RequestMeta{UserAgent: "test", IP: "127.0.0.1"})
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	return session
}

func TestRegisterAndLogin(t *testing.T) {
	env := newUserTestEnv(t)

	session := env.register(t)
	if session.AccessToken == "" || session.RefreshToken == "" {
		t.Fatal("tokens must be issued")
	}
	if session.ExpiresIn != 900 {
		t.Fatalf("expires_in = %d, want 900", session.ExpiresIn)
	}
	if session.User.Role != domain.RoleClient {
		t.Fatalf("role = %q, want client", session.User.Role)
	}
	if session.User.PasswordHash == "password123" {
		t.Fatal("password must be hashed")
	}

	logged, err := env.svc.Login(context.Background(), service.LoginInput{
		Email:    "IVAN@example.com",
		Password: "password123",
	}, service.RequestMeta{})
	if err != nil {
		t.Fatalf("login: %v", err)
	}
	if logged.User.ID != session.User.ID {
		t.Fatalf("user id = %s, want %s", logged.User.ID, session.User.ID)
	}

	if _, err := env.svc.Login(context.Background(), service.LoginInput{
		Email:    "ivan@example.com",
		Password: "wrong-password",
	}, service.RequestMeta{}); err != service.ErrUnauthorized {
		t.Fatalf("wrong password error = %v, want ErrUnauthorized", err)
	}
}

func TestRegisterDuplicateEmail(t *testing.T) {
	env := newUserTestEnv(t)
	env.register(t)

	_, err := env.svc.Register(context.Background(), service.RegisterInput{
		LastName: "Другой Иван", FirstName: "Другой Иван",
		Email:    "ivan@example.com",
		Password: "password123",
	}, service.RequestMeta{})
	if !errors.Is(err, service.ErrConflict) {
		t.Fatalf("error = %v, want ErrConflict", err)
	}
}

func TestRefreshRotatesToken(t *testing.T) {
	env := newUserTestEnv(t)
	session := env.register(t)

	refreshed, err := env.svc.Refresh(context.Background(), session.RefreshToken, service.RequestMeta{})
	if err != nil {
		t.Fatalf("refresh: %v", err)
	}
	if refreshed.RefreshToken == session.RefreshToken {
		t.Fatal("refresh token must rotate")
	}

	if _, err := env.svc.Refresh(context.Background(), session.RefreshToken, service.RequestMeta{}); err != service.ErrUnauthorized {
		t.Fatalf("old refresh token error = %v, want ErrUnauthorized", err)
	}
}

func TestChangePasswordRevokesSessions(t *testing.T) {
	env := newUserTestEnv(t)
	session := env.register(t)

	if err := env.svc.ChangePassword(
		context.Background(),
		session.User.ID,
		"password123",
		"new-password-456",
	); err != nil {
		t.Fatalf("change password: %v", err)
	}

	if _, err := env.svc.Login(context.Background(), service.LoginInput{
		Email:    "ivan@example.com",
		Password: "password123",
	}, service.RequestMeta{}); err != service.ErrUnauthorized {
		t.Fatalf("old password error = %v, want ErrUnauthorized", err)
	}
	if _, err := env.svc.Login(context.Background(), service.LoginInput{
		Email:    "ivan@example.com",
		Password: "new-password-456",
	}, service.RequestMeta{}); err != nil {
		t.Fatalf("new password login: %v", err)
	}
	if _, err := env.svc.Refresh(context.Background(), session.RefreshToken, service.RequestMeta{}); err != service.ErrUnauthorized {
		t.Fatalf("old refresh token error = %v, want ErrUnauthorized", err)
	}
}

func TestPasswordResetFlow(t *testing.T) {
	env := newUserTestEnv(t)
	session := env.register(t)

	token, err := env.svc.RequestPasswordReset(context.Background(), "ivan@example.com")
	if err != nil {
		t.Fatalf("request reset: %v", err)
	}
	if token == "" {
		t.Fatal("reset token must be returned to the caller")
	}

	if err := env.svc.ResetPassword(context.Background(), token, "reset-password-789"); err != nil {
		t.Fatalf("reset password: %v", err)
	}

	if _, err := env.svc.Login(context.Background(), service.LoginInput{
		Email:    "ivan@example.com",
		Password: "password123",
	}, service.RequestMeta{}); err != service.ErrUnauthorized {
		t.Fatalf("old password error = %v, want ErrUnauthorized", err)
	}
	if _, err := env.svc.Login(context.Background(), service.LoginInput{
		Email:    "ivan@example.com",
		Password: "reset-password-789",
	}, service.RequestMeta{}); err != nil {
		t.Fatalf("new password login: %v", err)
	}
	if _, err := env.svc.Refresh(context.Background(), session.RefreshToken, service.RequestMeta{}); err != service.ErrUnauthorized {
		t.Fatalf("old refresh token error = %v, want ErrUnauthorized", err)
	}
	if err := env.svc.ResetPassword(context.Background(), token, "another-password"); err == nil {
		t.Fatal("used reset token must be rejected")
	}
}

func TestPasswordResetUnknownEmail(t *testing.T) {
	env := newUserTestEnv(t)

	token, err := env.svc.RequestPasswordReset(context.Background(), "unknown@example.com")
	if err != nil {
		t.Fatalf("request reset: %v", err)
	}
	if token != "" {
		t.Fatalf("token = %q, want empty for unknown email", token)
	}
}

func TestAdminCreatesEmployee(t *testing.T) {
	env := newUserTestEnv(t)

	engineer, err := env.svc.CreateUser(context.Background(), uuid.New(), domain.RoleAdmin, service.CreateUserInput{
		LastName: "Инженер Павел", FirstName: "Инженер Павел",
		Email:    "engineer@example.com",
		Phone:    "+7 999 111-22-33",
		Password: "engineer-pass-123",
		Role:     domain.RoleEngineer,
	})
	if err != nil {
		t.Fatalf("create engineer: %v", err)
	}
	if engineer.Role != domain.RoleEngineer {
		t.Fatalf("role = %q, want engineer", engineer.Role)
	}
	if engineer.PasswordHash == "engineer-pass-123" {
		t.Fatal("password must be hashed")
	}

	if _, err := env.svc.Login(context.Background(), service.LoginInput{
		Email:    "engineer@example.com",
		Password: "engineer-pass-123",
	}, service.RequestMeta{}); err != nil {
		t.Fatalf("engineer login: %v", err)
	}

	manager, err := env.svc.CreateUser(context.Background(), uuid.New(), domain.RoleAdmin, service.CreateUserInput{
		LastName: "Менеджер Ольга", FirstName: "Менеджер Ольга",
		Email:    "manager@example.com",
		Password: "manager-pass-123",
		Role:     domain.RoleManager,
	})
	if err != nil {
		t.Fatalf("create manager: %v", err)
	}
	if manager.Role != domain.RoleManager {
		t.Fatalf("role = %q, want manager", manager.Role)
	}
}

func TestManagerCreatesUsers(t *testing.T) {
	env := newUserTestEnv(t)

	tests := []struct {
		role  domain.Role
		email string
		name  string
	}{
		{domain.RoleClient, "client-created@example.com", "Клиент"},
		{domain.RoleManager, "manager-created@example.com", "Менеджер"},
		{domain.RoleEngineer, "engineer-created@example.com", "Инженер"},
	}
	for _, tt := range tests {
		user, err := env.svc.CreateUser(context.Background(), uuid.New(), domain.RoleManager, service.CreateUserInput{
			LastName: tt.name, FirstName: tt.name,
			Email:    tt.email,
			Password: "password123",
			Role:     tt.role,
		})
		if err != nil {
			t.Fatalf("create %s: %v", tt.role, err)
		}
		if user.Role != tt.role {
			t.Fatalf("role = %q, want %q", user.Role, tt.role)
		}
	}

	if _, err := env.svc.CreateUser(
		context.Background(),
		uuid.New(),
		domain.RoleClient,
		service.CreateUserInput{
			LastName: "Клиент", FirstName: "Клиент",
			Email:    "forbidden@example.com",
			Password: "password123",
			Role:     domain.RoleEngineer,
		},
	); !errors.Is(err, service.ErrForbidden) {
		t.Fatalf("client actor error = %v, want ErrForbidden", err)
	}
}

func TestCreateUserRoleMustNotBeAdmin(t *testing.T) {
	env := newUserTestEnv(t)

	if _, err := env.svc.CreateUser(
		context.Background(),
		uuid.New(),
		domain.RoleAdmin,
		service.CreateUserInput{
			LastName: "Админ", FirstName: "Админ",
			Email:    "admin@example.com",
			Password: "password123",
			Role:     domain.RoleAdmin,
		},
	); !errors.Is(err, service.ErrValidation) {
		t.Fatalf("admin role error = %v, want ErrValidation", err)
	}
}

func TestAdminCreateUserDuplicateEmail(t *testing.T) {
	env := newUserTestEnv(t)
	input := service.CreateUserInput{
		LastName: "Инженер", FirstName: "Инженер",
		Email:    "engineer@example.com",
		Password: "password123",
		Role:     domain.RoleEngineer,
	}

	if _, err := env.svc.CreateUser(context.Background(), uuid.New(), domain.RoleAdmin, input); err != nil {
		t.Fatalf("first create: %v", err)
	}
	if _, err := env.svc.CreateUser(context.Background(), uuid.New(), domain.RoleAdmin, input); !errors.Is(err, service.ErrConflict) {
		t.Fatalf("duplicate error = %v, want ErrConflict", err)
	}
}

func TestLoginRejectsInactiveUser(t *testing.T) {
	env := newUserTestEnv(t)
	user, err := env.svc.CreateUser(context.Background(), uuid.New(), domain.RoleAdmin, service.CreateUserInput{
		LastName: "Инженер", FirstName: "Инженер",
		Email:    "engineer@example.com",
		Password: "password123",
		Role:     domain.RoleEngineer,
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	user.IsActive = false
	if err := env.users.Update(context.Background(), user); err != nil {
		t.Fatalf("deactivate: %v", err)
	}

	if _, err := env.svc.Login(context.Background(), service.LoginInput{
		Email:    "engineer@example.com",
		Password: "password123",
	}, service.RequestMeta{}); !errors.Is(err, service.ErrUnauthorized) {
		t.Fatalf("error = %v, want ErrUnauthorized", err)
	}
}

func TestRegisterAlwaysCreatesClient(t *testing.T) {
	env := newUserTestEnv(t)
	session := env.register(t)
	if session.User.Role != domain.RoleClient {
		t.Fatalf("role = %q, want client", session.User.Role)
	}
}

func TestListUsersRoleScoping(t *testing.T) {
	env := newUserTestEnv(t)
	env.register(t)

	if _, err := env.svc.CreateUser(context.Background(), uuid.New(), domain.RoleAdmin, service.CreateUserInput{
		LastName: "Инженер", FirstName: "Инженер",
		Email:    "engineer@example.com",
		Password: "password123",
		Role:     domain.RoleEngineer,
	}); err != nil {
		t.Fatalf("create engineer: %v", err)
	}
	if _, err := env.svc.CreateUser(context.Background(), uuid.New(), domain.RoleAdmin, service.CreateUserInput{
		LastName: "Менеджер", FirstName: "Менеджер",
		Email:    "manager@example.com",
		Password: "password123",
		Role:     domain.RoleManager,
	}); err != nil {
		t.Fatalf("create manager: %v", err)
	}

	adminUsers, total, err := env.svc.ListUsers(context.Background(), service.ListUsersInput{
		ActorID:   uuid.New(),
		ActorRole: domain.RoleAdmin,
	})
	if err != nil {
		t.Fatalf("admin list: %v", err)
	}
	if total != 3 || len(adminUsers) != 3 {
		t.Fatalf("admin users = %d/%d, want 3", len(adminUsers), total)
	}

	engineerRole := domain.RoleEngineer
	managerUsers, total, err := env.svc.ListUsers(context.Background(), service.ListUsersInput{
		ActorID:   uuid.New(),
		ActorRole: domain.RoleManager,
		Role:      &engineerRole,
	})
	if err != nil {
		t.Fatalf("manager list: %v", err)
	}
	if total != 1 || len(managerUsers) != 1 || managerUsers[0].Role != domain.RoleEngineer {
		t.Fatalf("manager users = %+v, want one engineer", managerUsers)
	}

	clientRole := domain.RoleClient
	managerUsers, total, err = env.svc.ListUsers(context.Background(), service.ListUsersInput{
		ActorID:   uuid.New(),
		ActorRole: domain.RoleManager,
		Role:      &clientRole,
	})
	if err != nil {
		t.Fatalf("manager client filter: %v", err)
	}
	if total != 1 || len(managerUsers) != 1 || managerUsers[0].Role != domain.RoleClient {
		t.Fatalf("manager client users = %+v, want one client", managerUsers)
	}

	allManagerUsers, total, err := env.svc.ListUsers(context.Background(), service.ListUsersInput{
		ActorID:   uuid.New(),
		ActorRole: domain.RoleManager,
	})
	if err != nil {
		t.Fatalf("manager all list: %v", err)
	}
	if total != 3 || len(allManagerUsers) != 3 {
		t.Fatalf("manager all users = %d/%d, want 3 non-admin users", len(allManagerUsers), total)
	}

	adminRole := domain.RoleAdmin
	if _, _, err := env.svc.ListUsers(context.Background(), service.ListUsersInput{
		ActorID:   uuid.New(),
		ActorRole: domain.RoleManager,
		Role:      &adminRole,
	}); !errors.Is(err, service.ErrForbidden) {
		t.Fatalf("manager admin filter error = %v, want ErrForbidden", err)
	}

	if _, _, err := env.svc.ListUsers(context.Background(), service.ListUsersInput{
		ActorID:   uuid.New(),
		ActorRole: domain.RoleClient,
	}); !errors.Is(err, service.ErrForbidden) {
		t.Fatalf("client list error = %v, want ErrForbidden", err)
	}
}

func TestUpdateUser(t *testing.T) {
	env := newUserTestEnv(t)
	engineer, err := env.svc.CreateUser(context.Background(), uuid.New(), domain.RoleAdmin, service.CreateUserInput{
		LastName: "Инженер", FirstName: "Инженер",
		Email:    "engineer@example.com",
		Password: "password123",
		Role:     domain.RoleEngineer,
	})
	if err != nil {
		t.Fatalf("create engineer: %v", err)
	}

	newName := "Ведущий инженер"
	newRole := domain.RoleManager
	updated, err := env.svc.UpdateUser(context.Background(), service.UpdateUserInput{
		ActorID:   uuid.New(),
		ActorRole: domain.RoleAdmin,
		UserID:    engineer.ID,
		LastName:  &newName,
		FirstName: &newName,
		Role:      &newRole,
	})
	if err != nil {
		t.Fatalf("update engineer: %v", err)
	}
	if updated.LastName != newName || updated.FirstName != newName || updated.Role != domain.RoleManager {
		t.Fatalf("updated = %+v", updated)
	}

	if _, err := env.svc.UpdateUser(context.Background(), service.UpdateUserInput{
		ActorID:   uuid.New(),
		ActorRole: domain.RoleManager,
		UserID:    engineer.ID,
		LastName:  &newName,
		FirstName: &newName,
	}); !errors.Is(err, service.ErrForbidden) {
		t.Fatalf("manager update error = %v, want ErrForbidden", err)
	}

	clientSession := env.register(t)
	clientRole := domain.RoleEngineer
	if _, err := env.svc.UpdateUser(context.Background(), service.UpdateUserInput{
		ActorID:   uuid.New(),
		ActorRole: domain.RoleAdmin,
		UserID:    clientSession.User.ID,
		Role:      &clientRole,
	}); !errors.Is(err, service.ErrValidation) {
		t.Fatalf("client role error = %v, want ErrValidation", err)
	}

	admin := &domain.User{
		ID:       uuid.New(),
		Role:     domain.RoleAdmin,
		LastName: "Администратор", FirstName: "Администратор",
		Email:    "admin@example.com",
		IsActive: true,
	}
	if err := env.users.Create(context.Background(), admin); err != nil {
		t.Fatalf("create admin: %v", err)
	}
	if _, err := env.svc.UpdateUser(context.Background(), service.UpdateUserInput{
		ActorID:   uuid.New(),
		ActorRole: domain.RoleAdmin,
		UserID:    admin.ID,
		LastName:  &newName,
		FirstName: &newName,
	}); !errors.Is(err, service.ErrForbidden) {
		t.Fatalf("admin target error = %v, want ErrForbidden", err)
	}
}

func TestDeactivateUserRevokesSessions(t *testing.T) {
	env := newUserTestEnv(t)
	engineer, err := env.svc.CreateUser(context.Background(), uuid.New(), domain.RoleAdmin, service.CreateUserInput{
		LastName: "Инженер", FirstName: "Инженер",
		Email:    "engineer@example.com",
		Password: "password123",
		Role:     domain.RoleEngineer,
	})
	if err != nil {
		t.Fatalf("create engineer: %v", err)
	}
	session, err := env.svc.Login(context.Background(), service.LoginInput{
		Email:    "engineer@example.com",
		Password: "password123",
	}, service.RequestMeta{})
	if err != nil {
		t.Fatalf("login: %v", err)
	}

	inactive := false
	if _, err := env.svc.UpdateUser(context.Background(), service.UpdateUserInput{
		ActorID:   uuid.New(),
		ActorRole: domain.RoleAdmin,
		UserID:    engineer.ID,
		IsActive:  &inactive,
	}); err != nil {
		t.Fatalf("deactivate: %v", err)
	}

	if _, err := env.svc.Refresh(context.Background(), session.RefreshToken, service.RequestMeta{}); !errors.Is(err, service.ErrUnauthorized) {
		t.Fatalf("refresh after deactivate error = %v, want ErrUnauthorized", err)
	}
	if _, err := env.svc.Login(context.Background(), service.LoginInput{
		Email:    "engineer@example.com",
		Password: "password123",
	}, service.RequestMeta{}); !errors.Is(err, service.ErrUnauthorized) {
		t.Fatalf("login after deactivate error = %v, want ErrUnauthorized", err)
	}
	if _, err := env.svc.CreateUser(context.Background(), uuid.New(), domain.RoleAdmin, service.CreateUserInput{
		LastName: "Инженер", FirstName: "Инженер",
		Email:    "engineer@example.com",
		Password: "password123",
		Role:     domain.RoleEngineer,
	}); !errors.Is(err, service.ErrConflict) {
		t.Fatalf("duplicate inactive email error = %v, want ErrConflict", err)
	}
}

func TestUpdateEngineerCompetencies(t *testing.T) {
	env := newUserTestEnv(t)
	engineer, err := env.svc.CreateUser(context.Background(), uuid.New(), domain.RoleAdmin, service.CreateUserInput{
		LastName: "Инженер", FirstName: "Инженер",
		Email:    "engineer@example.com",
		Password: "password123",
		Role:     domain.RoleEngineer,
	})
	if err != nil {
		t.Fatalf("create engineer: %v", err)
	}

	taskTypeA, taskTypeB := uuid.New(), uuid.New()
	if _, err := env.svc.UpdateCompetencies(context.Background(), service.UpdateCompetenciesInput{
		ActorID:     uuid.New(),
		ActorRole:   domain.RoleManager,
		UserID:      engineer.ID,
		TaskTypeIDs: []uuid.UUID{taskTypeA, taskTypeB, taskTypeA},
	}); err != nil {
		t.Fatalf("update competencies: %v", err)
	}

	ids, err := env.competencies.ListTaskTypeIDs(context.Background(), engineer.ID)
	if err != nil {
		t.Fatalf("list competencies: %v", err)
	}
	if len(ids) != 2 {
		t.Fatalf("competencies = %v, want 2 unique task types", ids)
	}

	if _, err := env.svc.UpdateCompetencies(context.Background(), service.UpdateCompetenciesInput{
		ActorID:   uuid.New(),
		ActorRole: domain.RoleAdmin,
		UserID:    engineer.ID,
	}); err != nil {
		t.Fatalf("clear competencies: %v", err)
	}
	ids, err = env.competencies.ListTaskTypeIDs(context.Background(), engineer.ID)
	if err != nil {
		t.Fatalf("list cleared competencies: %v", err)
	}
	if len(ids) != 0 {
		t.Fatalf("competencies = %v, want empty", ids)
	}
}

func TestCompetenciesOnlyForEngineersAndManagers(t *testing.T) {
	env := newUserTestEnv(t)
	client := env.register(t)

	if _, err := env.svc.UpdateCompetencies(context.Background(), service.UpdateCompetenciesInput{
		ActorID:   uuid.New(),
		ActorRole: domain.RoleManager,
		UserID:    client.User.ID,
	}); !errors.Is(err, service.ErrValidation) {
		t.Fatalf("client target error = %v, want ErrValidation", err)
	}

	engineer, err := env.svc.CreateUser(context.Background(), uuid.New(), domain.RoleAdmin, service.CreateUserInput{
		LastName: "Инженер", FirstName: "Инженер",
		Email:    "engineer@example.com",
		Password: "password123",
		Role:     domain.RoleEngineer,
	})
	if err != nil {
		t.Fatalf("create engineer: %v", err)
	}

	if _, err := env.svc.UpdateCompetencies(context.Background(), service.UpdateCompetenciesInput{
		ActorID:   uuid.New(),
		ActorRole: domain.RoleClient,
		UserID:    engineer.ID,
	}); !errors.Is(err, service.ErrForbidden) {
		t.Fatalf("client actor error = %v, want ErrForbidden", err)
	}
	if _, err := env.svc.UpdateCompetencies(context.Background(), service.UpdateCompetenciesInput{
		ActorID:   uuid.New(),
		ActorRole: domain.RoleEngineer,
		UserID:    engineer.ID,
	}); !errors.Is(err, service.ErrForbidden) {
		t.Fatalf("engineer actor error = %v, want ErrForbidden", err)
	}
}

func TestLogoutRevokesRefreshToken(t *testing.T) {
	env := newUserTestEnv(t)
	session := env.register(t)

	if err := env.svc.Logout(context.Background(), session.RefreshToken); err != nil {
		t.Fatalf("logout: %v", err)
	}
	if _, err := env.svc.Refresh(context.Background(), session.RefreshToken, service.RequestMeta{}); !errors.Is(err, service.ErrUnauthorized) {
		t.Fatalf("refresh after logout error = %v, want ErrUnauthorized", err)
	}
}
