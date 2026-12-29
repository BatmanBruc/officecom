package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"officecom/backend/internal/auth"
	"officecom/backend/internal/domain"
	"officecom/backend/internal/repository"
)

const (
	minPasswordLength = 8
	maxPasswordLength = 72
)

// RequestMeta — метаданные HTTP-запроса для сессии.
type RequestMeta struct {
	UserAgent string
	IP        string
}

// AuthSession — выданная пара токенов и пользователь.
type AuthSession struct {
	AccessToken  string       `json:"access_token"`
	RefreshToken string       `json:"refresh_token"`
	ExpiresIn    int64        `json:"expires_in"`
	User         *domain.User `json:"user"`
}

// RegisterInput — регистрация клиента.
type RegisterInput struct {
	LastName   string
	FirstName  string
	MiddleName string
	Email      string
	Phone      string
	Password   string
}

// LoginInput — вход по email и паролю.
type LoginInput struct {
	Email    string
	Password string
}

// ListUsersInput — параметры списка пользователей.
type ListUsersInput struct {
	ActorID   uuid.UUID
	ActorRole domain.Role

	Role       *domain.Role
	TaskTypeID *uuid.UUID
	IsActive   *bool
	Search     string
	Page       repository.Page
}

// UpdateUserInput — изменение сотрудника администратором.
type UpdateUserInput struct {
	ActorID   uuid.UUID
	ActorRole domain.Role
	UserID    uuid.UUID

	LastName         *string
	FirstName        *string
	MiddleName       *string
	Email            *string
	Phone            *string
	ClientType       *domain.ClientType
	OrganizationName *string
	INN              *string
	Role             *domain.Role
	IsActive         *bool
	Sections         *[]string
}

// UpdateCompetenciesInput — замена набора типов задач инженера.
type UpdateCompetenciesInput struct {
	ActorID     uuid.UUID
	ActorRole   domain.Role
	UserID      uuid.UUID
	TaskTypeIDs []uuid.UUID
}

// UserService — регистрация, вход, сессии и пароли.
type UserService struct {
	tokens           *auth.Manager
	users            repository.UserRepository
	refreshTokens    repository.RefreshTokenRepository
	resetTokens      repository.PasswordResetTokenRepository
	competencies     repository.CompetencyRepository
	refreshTTL       time.Duration
	passwordResetTTL time.Duration
}

// NewUserService создаёт сервис пользователей и сессий.
func NewUserService(
	tokens *auth.Manager,
	users repository.UserRepository,
	refreshTokens repository.RefreshTokenRepository,
	resetTokens repository.PasswordResetTokenRepository,
	competencies repository.CompetencyRepository,
	refreshTTL time.Duration,
	passwordResetTTL time.Duration,
) *UserService {
	return &UserService{
		tokens:           tokens,
		users:            users,
		refreshTokens:    refreshTokens,
		resetTokens:      resetTokens,
		competencies:     competencies,
		refreshTTL:       refreshTTL,
		passwordResetTTL: passwordResetTTL,
	}
}

// Register создаёт клиента и сразу выдаёт сессию.
func (s *UserService) Register(
	ctx context.Context,
	input RegisterInput,
	meta RequestMeta,
) (*AuthSession, error) {
	email, err := normalizeEmail(input.Email)
	if err != nil {
		return nil, err
	}
	lastName, firstName, middleName, err := normalizePersonName(
		input.LastName,
		input.FirstName,
		input.MiddleName,
	)
	if err != nil {
		return nil, err
	}
	if err := validatePassword(input.Password); err != nil {
		return nil, err
	}

	phone := strings.TrimSpace(input.Phone)
	if phone != "" {
		if err := validatePhone(phone); err != nil {
			return nil, err
		}
	}

	passwordHash, err := hashPassword(input.Password)
	if err != nil {
		return nil, err
	}

	user := &domain.User{
		ID:           uuid.New(),
		Role:         domain.RoleClient,
		ClientType:   domain.ClientTypeIndividual,
		LastName:     lastName,
		FirstName:    firstName,
		MiddleName:   middleName,
		Email:        email,
		Phone:        phone,
		PasswordHash: passwordHash,
		IsActive:     true,
	}

	if err := s.users.Create(ctx, user); err != nil {
		if errors.Is(err, repository.ErrConflict) {
			return nil, conflict("пользователь с таким email уже существует")
		}
		return nil, mapRepositoryError(err)
	}

	return s.issueSession(ctx, user, meta)
}

// CreateUserInput — создание пользователя менеджером или администратором.
type CreateUserInput struct {
	LastName         string
	FirstName        string
	MiddleName       string
	Email            string
	Phone            string
	ClientType       domain.ClientType
	OrganizationName string
	INN              string
	Password         string
	Role             domain.Role
	Sections         *[]string
}

// CreateUser создаёт клиента, менеджера или инженера.
//
// Менеджер и администратор могут создавать эти роли; создать администратора
// через API нельзя. Публичная регистрация по-прежнему создаёт только клиента.
func (s *UserService) CreateUser(
	ctx context.Context,
	actorID uuid.UUID,
	actorRole domain.Role,
	input CreateUserInput,
) (*domain.User, error) {
	_ = actorID // оставлено для будущего аудита действий

	if actorRole != domain.RoleManager && actorRole != domain.RoleAdmin {
		return nil, fmt.Errorf("%w: создавать пользователей может менеджер или администратор", ErrForbidden)
	}
	if input.Role != domain.RoleClient &&
		input.Role != domain.RoleManager &&
		input.Role != domain.RoleEngineer {
		return nil, invalid("роль должна быть client, manager или engineer")
	}

	email, err := normalizeEmail(input.Email)
	if err != nil {
		return nil, err
	}
	lastName := strings.TrimSpace(input.LastName)
	firstName := strings.TrimSpace(input.FirstName)
	middleName := strings.TrimSpace(input.MiddleName)
	clientType := domain.ClientTypeIndividual
	organizationName := ""
	inn := ""
	if input.Role == domain.RoleClient {
		if input.ClientType != "" {
			clientType = input.ClientType
		}
		if !clientType.Valid() {
			return nil, invalid("вид клиента должен быть individual или organization")
		}
		if clientType == domain.ClientTypeOrganization {
			if err := validateOptionalPersonName(lastName, firstName, middleName); err != nil {
				return nil, err
			}
			organizationName, err = normalizeOrganizationName(input.OrganizationName)
			if err != nil {
				return nil, err
			}
			inn, err = normalizeINN(input.INN)
			if err != nil {
				return nil, err
			}
		} else {
			lastName, firstName, middleName, err = normalizePersonName(
				lastName, firstName, middleName,
			)
			if err != nil {
				return nil, err
			}
		}
	} else {
		lastName, firstName, middleName, err = normalizePersonName(
			lastName, firstName, middleName,
		)
		if err != nil {
			return nil, err
		}
	}
	if err != nil {
		return nil, err
	}
	if err := validatePassword(input.Password); err != nil {
		return nil, err
	}

	phone := strings.TrimSpace(input.Phone)
	if phone != "" {
		if err := validatePhone(phone); err != nil {
			return nil, err
		}
	}

	passwordHash, err := hashPassword(input.Password)
	if err != nil {
		return nil, err
	}

	sections := domain.DefaultSectionsForRole(input.Role)
	if input.Sections != nil {
		sections = domain.NormalizeSections(input.Role, *input.Sections)
	}
	user := &domain.User{
		ID:               uuid.New(),
		Role:             input.Role,
		ClientType:       clientType,
		OrganizationName: organizationName,
		INN:              inn,
		LastName:         lastName,
		FirstName:        firstName,
		MiddleName:       middleName,
		Email:            email,
		Phone:            phone,
		PasswordHash:     passwordHash,
		Sections:         sections,
		IsActive:         true,
	}

	if err := s.users.Create(ctx, user); err != nil {
		if errors.Is(err, repository.ErrConflict) {
			return nil, conflict("пользователь с таким email уже существует")
		}
		return nil, mapRepositoryError(err)
	}

	return user, nil
}

// ListUsers возвращает пользователей с ролевой фильтрацией.
//
// Менеджер видит клиентов, менеджеров и инженеров, но не администраторов;
// администратор видит всех.
func (s *UserService) ListUsers(
	ctx context.Context,
	input ListUsersInput,
) ([]domain.User, int64, error) {
	if input.Role != nil && !input.Role.Valid() {
		return nil, 0, invalid("неподдерживаемая роль %q", *input.Role)
	}

	filter := repository.UserFilter{
		TaskTypeID: input.TaskTypeID,
		IsActive:   input.IsActive,
		Search:     input.Search,
		Page:       input.Page,
	}

	switch input.ActorRole {
	case domain.RoleManager:
		if input.Role != nil && *input.Role == domain.RoleAdmin {
			return nil, 0, fmt.Errorf("%w: менеджер не видит администраторов", ErrForbidden)
		}
		filter.Role = input.Role
		if input.Role == nil {
			filter.ExcludeAdmins = true
		}
		if input.Role != nil && *input.Role == domain.RoleEngineer {
			filter.PreloadCompetencies = true
		}
	case domain.RoleAdmin:
		filter.Role = input.Role
		if input.Role != nil && *input.Role == domain.RoleEngineer {
			filter.PreloadCompetencies = true
		}
	default:
		return nil, 0, fmt.Errorf("%w: список пользователей доступен менеджеру и администратору", ErrForbidden)
	}

	users, total, err := s.users.List(ctx, filter)
	if err != nil {
		return nil, 0, mapRepositoryError(err)
	}
	return users, total, nil
}

// UpdateUser изменяет сотрудника: имя, контакты, роль, активность.
func (s *UserService) UpdateUser(
	ctx context.Context,
	input UpdateUserInput,
) (*domain.User, error) {
	if input.ActorRole != domain.RoleAdmin {
		return nil, fmt.Errorf("%w: изменять пользователей может только администратор", ErrForbidden)
	}

	user, err := s.users.FindByID(ctx, input.UserID)
	if err != nil {
		return nil, mapRepositoryError(err)
	}
	if user.Role == domain.RoleAdmin {
		return nil, fmt.Errorf("%w: изменять администратора нельзя", ErrForbidden)
	}

	if input.Role != nil {
		if !input.Role.Valid() || (*input.Role != domain.RoleManager && *input.Role != domain.RoleEngineer) {
			return nil, invalid("роль должна быть manager или engineer")
		}
		if user.Role == domain.RoleClient {
			return nil, invalid("нельзя менять роль клиента через управление сотрудниками")
		}
	}

	if input.LastName == nil && input.FirstName == nil && input.MiddleName == nil &&
		input.Email == nil && input.Phone == nil &&
		input.ClientType == nil && input.OrganizationName == nil && input.INN == nil &&
		input.Role == nil && input.IsActive == nil && input.Sections == nil {
		return nil, invalid("нет полей для изменения")
	}

	if input.LastName != nil {
		user.LastName = strings.TrimSpace(*input.LastName)
	}
	if input.FirstName != nil {
		user.FirstName = strings.TrimSpace(*input.FirstName)
	}
	if input.MiddleName != nil {
		user.MiddleName = strings.TrimSpace(*input.MiddleName)
	}
	if user.Role == domain.RoleClient {
		if input.ClientType != nil {
			if !input.ClientType.Valid() {
				return nil, invalid("вид клиента должен быть individual или organization")
			}
			user.ClientType = *input.ClientType
		}
		if user.ClientType == "" {
			user.ClientType = domain.ClientTypeIndividual
		}
		if input.OrganizationName != nil {
			user.OrganizationName = strings.TrimSpace(*input.OrganizationName)
		}
		if user.ClientType == domain.ClientTypeOrganization {
			if err := validateOptionalPersonName(
				user.LastName, user.FirstName, user.MiddleName,
			); err != nil {
				return nil, err
			}
			organizationName, err := normalizeOrganizationName(user.OrganizationName)
			if err != nil {
				return nil, err
			}
			user.OrganizationName = organizationName
			if input.INN != nil {
				inn, err := normalizeINN(*input.INN)
				if err != nil {
					return nil, err
				}
				user.INN = inn
			}
		} else {
			if input.LastName != nil || input.FirstName != nil || input.MiddleName != nil ||
				input.ClientType != nil {
				lastName, firstName, middleName, err := normalizePersonName(
					user.LastName, user.FirstName, user.MiddleName,
				)
				if err != nil {
					return nil, err
				}
				user.LastName = lastName
				user.FirstName = firstName
				user.MiddleName = middleName
			}
			user.OrganizationName = ""
			user.INN = ""
		}
	} else if input.LastName != nil || input.FirstName != nil || input.MiddleName != nil {
		lastName, firstName, middleName, err := normalizePersonName(
			user.LastName, user.FirstName, user.MiddleName,
		)
		if err != nil {
			return nil, err
		}
		user.LastName = lastName
		user.FirstName = firstName
		user.MiddleName = middleName
	}

	if user.Role != domain.RoleClient {
		user.INN = ""
	}

	if input.Email != nil {
		email, err := normalizeEmail(*input.Email)
		if err != nil {
			return nil, err
		}
		user.Email = email
	}

	if input.Phone != nil {
		phone := strings.TrimSpace(*input.Phone)
		if phone != "" {
			if err := validatePhone(phone); err != nil {
				return nil, err
			}
		}
		user.Phone = phone
	}

	roleChanged := false
	if input.Role != nil && *input.Role != user.Role {
		user.Role = *input.Role
		roleChanged = true
	}

	if input.Sections != nil {
		user.Sections = domain.NormalizeSections(user.Role, *input.Sections)
	} else if roleChanged || len(user.Sections) == 0 {
		user.Sections = domain.DefaultSectionsForRole(user.Role)
	} else {
		user.Sections = domain.NormalizeSections(user.Role, user.Sections)
	}
	if user.Role == domain.RoleClient {
		user.Sections = []string{}
	}

	deactivated := false
	if input.IsActive != nil {
		if !*input.IsActive {
			deactivated = true
		}
		user.IsActive = *input.IsActive
	}

	if err := s.users.Update(ctx, user); err != nil {
		if errors.Is(err, repository.ErrConflict) {
			return nil, conflict("пользователь с таким email уже существует")
		}
		return nil, mapRepositoryError(err)
	}

	if roleChanged || deactivated {
		now := time.Now().UTC()
		if _, err := s.refreshTokens.RevokeAllForUser(ctx, user.ID, now); err != nil {
			return nil, mapRepositoryError(err)
		}
		if _, err := s.resetTokens.InvalidateForUser(ctx, user.ID, now); err != nil {
			return nil, mapRepositoryError(err)
		}
	}

	return user, nil
}

// UpdateCompetencies заменяет набор типов задач, которые инженер умеет выполнять.
//
// Компетенция — это связь «инженер ↔ тип задачи»; отдельного уровня или
// сертификата в текущей модели нет. Пустой список очищает компетенции.
func (s *UserService) UpdateCompetencies(
	ctx context.Context,
	input UpdateCompetenciesInput,
) (*domain.User, error) {
	if input.ActorRole != domain.RoleManager && input.ActorRole != domain.RoleAdmin {
		return nil, fmt.Errorf("%w: управлять компетенциями может менеджер или администратор", ErrForbidden)
	}

	user, err := s.users.FindByID(ctx, input.UserID)
	if err != nil {
		return nil, mapRepositoryError(err)
	}
	if user.Role != domain.RoleEngineer {
		return nil, invalid("компетенции задаются только инженеру")
	}

	if err := s.competencies.Replace(ctx, input.UserID, input.TaskTypeIDs); err != nil {
		if errors.Is(err, repository.ErrInvalidReference) {
			return nil, invalid("один или несколько типов задач не найдены")
		}
		return nil, mapRepositoryError(err)
	}

	return s.users.FindByID(ctx, input.UserID)
}

// Login проверяет пароль и выдаёт сессию.
func (s *UserService) Login(
	ctx context.Context,
	input LoginInput,
	meta RequestMeta,
) (*AuthSession, error) {
	email, err := normalizeEmail(input.Email)
	if err != nil {
		return nil, ErrUnauthorized
	}

	user, err := s.users.FindByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrUnauthorized
		}
		return nil, mapRepositoryError(err)
	}
	if !user.IsActive {
		return nil, ErrUnauthorized
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(input.Password)); err != nil {
		return nil, ErrUnauthorized
	}

	return s.issueSession(ctx, user, meta)
}

// Refresh ротирует refresh-токен и выдаёт новую сессию.
func (s *UserService) Refresh(
	ctx context.Context,
	rawToken string,
	meta RequestMeta,
) (*AuthSession, error) {
	if strings.TrimSpace(rawToken) == "" {
		return nil, ErrUnauthorized
	}

	token, err := s.refreshTokens.FindActiveByHash(ctx, hashToken(rawToken))
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrUnauthorized
		}
		return nil, mapRepositoryError(err)
	}

	user, err := s.users.FindByID(ctx, token.UserID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrUnauthorized
		}
		return nil, mapRepositoryError(err)
	}
	if !user.IsActive {
		return nil, ErrUnauthorized
	}

	if err := s.refreshTokens.Revoke(ctx, token.ID, time.Now().UTC()); err != nil {
		return nil, mapRepositoryError(err)
	}

	return s.issueSession(ctx, user, meta)
}

// Logout отзывает refresh-токен. Повторный вызов безопасен.
func (s *UserService) Logout(ctx context.Context, rawToken string) error {
	if strings.TrimSpace(rawToken) == "" {
		return nil
	}

	token, err := s.refreshTokens.FindActiveByHash(ctx, hashToken(rawToken))
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil
		}
		return mapRepositoryError(err)
	}
	return mapRepositoryError(s.refreshTokens.Revoke(ctx, token.ID, time.Now().UTC()))
}

// Me возвращает активного пользователя по ID.
func (s *UserService) Me(ctx context.Context, userID uuid.UUID) (*domain.User, error) {
	user, err := s.users.FindByID(ctx, userID)
	if err != nil {
		return nil, mapRepositoryError(err)
	}
	if !user.IsActive {
		return nil, ErrUnauthorized
	}
	return user, nil
}

// ChangePassword меняет пароль и отзывает все refresh-сессии.
func (s *UserService) ChangePassword(
	ctx context.Context,
	userID uuid.UUID,
	currentPassword, newPassword string,
) error {
	if err := validatePassword(newPassword); err != nil {
		return err
	}

	user, err := s.users.FindByID(ctx, userID)
	if err != nil {
		return mapRepositoryError(err)
	}
	if !user.IsActive {
		return ErrUnauthorized
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(currentPassword)); err != nil {
		return ErrUnauthorized
	}

	passwordHash, err := hashPassword(newPassword)
	if err != nil {
		return err
	}
	user.PasswordHash = passwordHash
	if err := s.users.Update(ctx, user); err != nil {
		return mapRepositoryError(err)
	}

	if _, err := s.refreshTokens.RevokeAllForUser(ctx, userID, time.Now().UTC()); err != nil {
		return mapRepositoryError(err)
	}
	if _, err := s.resetTokens.InvalidateForUser(ctx, userID, time.Now().UTC()); err != nil {
		return mapRepositoryError(err)
	}
	return nil
}

// RequestPasswordReset создаёт одноразовый токен сброса.
//
// Возвращает raw-токен для отправки письмом. Если пользователь не найден,
// возвращает пустую строку без ошибки — это защита от перечисления аккаунтов.
func (s *UserService) RequestPasswordReset(ctx context.Context, email string) (string, error) {
	normalized, err := normalizeEmail(email)
	if err != nil {
		return "", nil
	}

	user, err := s.users.FindByEmail(ctx, normalized)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return "", nil
		}
		return "", mapRepositoryError(err)
	}
	if !user.IsActive {
		return "", nil
	}

	now := time.Now().UTC()
	if _, err := s.resetTokens.InvalidateForUser(ctx, user.ID, now); err != nil {
		return "", mapRepositoryError(err)
	}

	rawToken, err := generateOpaqueToken()
	if err != nil {
		return "", fmt.Errorf("generate password reset token: %w", err)
	}
	reset := &domain.PasswordResetToken{
		ID:        uuid.New(),
		UserID:    user.ID,
		TokenHash: hashToken(rawToken),
		ExpiresAt: now.Add(s.passwordResetTTL),
	}
	if err := s.resetTokens.Create(ctx, reset); err != nil {
		return "", mapRepositoryError(err)
	}
	return rawToken, nil
}

// ResetPassword меняет пароль по одноразовому токену.
func (s *UserService) ResetPassword(ctx context.Context, rawToken, newPassword string) error {
	if strings.TrimSpace(rawToken) == "" {
		return invalid("токен сброса обязателен")
	}
	if err := validatePassword(newPassword); err != nil {
		return err
	}

	reset, err := s.resetTokens.FindActiveByHash(ctx, hashToken(rawToken))
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return invalid("токен недействителен или истёк")
		}
		return mapRepositoryError(err)
	}

	user, err := s.users.FindByID(ctx, reset.UserID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return invalid("пользователь не найден")
		}
		return mapRepositoryError(err)
	}
	if !user.IsActive {
		return ErrUnauthorized
	}

	now := time.Now().UTC()
	if err := s.resetTokens.MarkUsed(ctx, reset.ID, now); err != nil {
		return mapRepositoryError(err)
	}

	passwordHash, err := hashPassword(newPassword)
	if err != nil {
		return err
	}
	user.PasswordHash = passwordHash
	if err := s.users.Update(ctx, user); err != nil {
		return mapRepositoryError(err)
	}

	if _, err := s.refreshTokens.RevokeAllForUser(ctx, user.ID, now); err != nil {
		return mapRepositoryError(err)
	}
	if _, err := s.resetTokens.InvalidateForUser(ctx, user.ID, now); err != nil {
		return mapRepositoryError(err)
	}
	return nil
}

func (s *UserService) issueSession(
	ctx context.Context,
	user *domain.User,
	meta RequestMeta,
) (*AuthSession, error) {
	accessToken, err := s.tokens.IssueAccess(user)
	if err != nil {
		return nil, fmt.Errorf("issue access token: %w", err)
	}

	rawRefresh, err := generateOpaqueToken()
	if err != nil {
		return nil, fmt.Errorf("generate refresh token: %w", err)
	}
	refresh := &domain.RefreshToken{
		ID:        uuid.New(),
		UserID:    user.ID,
		TokenHash: hashToken(rawRefresh),
		ExpiresAt: time.Now().UTC().Add(s.refreshTTL),
		UserAgent: truncate(meta.UserAgent, 255),
		IP:        truncate(meta.IP, 64),
	}
	if err := s.refreshTokens.Create(ctx, refresh); err != nil {
		return nil, mapRepositoryError(err)
	}

	return &AuthSession{
		AccessToken:  accessToken,
		RefreshToken: rawRefresh,
		ExpiresIn:    int64(s.tokens.AccessTTL().Seconds()),
		User:         user,
	}, nil
}

func normalizePersonName(lastName, firstName, middleName string) (string, string, string, error) {
	lastName = strings.TrimSpace(lastName)
	firstName = strings.TrimSpace(firstName)
	middleName = strings.TrimSpace(middleName)

	if lastName == "" || len(lastName) > 100 {
		return "", "", "", invalid("фамилия обязательна и не должна превышать 100 символов")
	}
	if firstName == "" || len(firstName) > 100 {
		return "", "", "", invalid("имя обязательно и не должно превышать 100 символов")
	}
	if len(middleName) > 100 {
		return "", "", "", invalid("отчество не должно превышать 100 символов")
	}
	return lastName, firstName, middleName, nil
}

func validateOptionalPersonName(lastName, firstName, middleName string) error {
	if len(lastName) > 100 || len(firstName) > 100 || len(middleName) > 100 {
		return invalid("ФИО не должно превышать 100 символов в каждом поле")
	}
	return nil
}

func normalizeOrganizationName(raw string) (string, error) {
	name := strings.TrimSpace(raw)
	if name == "" || len(name) > 255 {
		return "", invalid("название организации обязательно и не должно превышать 255 символов")
	}
	return name, nil
}

func normalizeINN(raw string) (string, error) {
	inn := strings.TrimSpace(raw)
	if inn == "" {
		return "", nil
	}
	if len(inn) != 10 && len(inn) != 12 {
		return "", invalid("ИНН должен содержать 10 или 12 цифр")
	}
	for _, char := range inn {
		if char < '0' || char > '9' {
			return "", invalid("ИНН должен содержать только цифры")
		}
	}
	return inn, nil
}

func normalizeEmail(raw string) (string, error) {
	email := strings.ToLower(strings.TrimSpace(raw))
	if email == "" {
		return "", invalid("email обязателен")
	}
	address, err := mail.ParseAddress(email)
	if err != nil || address.Address != email {
		return "", invalid("некорректный email")
	}
	return email, nil
}

func validatePassword(password string) error {
	if len(password) < minPasswordLength {
		return invalid("пароль должен быть не короче %d символов", minPasswordLength)
	}
	if len(password) > maxPasswordLength {
		return invalid("пароль должен быть не длиннее %d символов", maxPasswordLength)
	}
	return nil
}

func hashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", fmt.Errorf("hash password: %w", err)
	}
	return string(hash), nil
}

func generateOpaqueToken() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

func hashToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

func truncate(value string, limit int) string {
	value = strings.TrimSpace(value)
	if len(value) <= limit {
		return value
	}
	return value[:limit]
}
