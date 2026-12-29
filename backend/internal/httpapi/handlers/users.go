package handlers

import (
	"context"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"officecom/backend/internal/domain"
	"officecom/backend/internal/httpapi/middleware"
	"officecom/backend/internal/httpapi/response"
	"officecom/backend/internal/repository"
	"officecom/backend/internal/service"
)

// UserManagementService — админское управление пользователями.
type UserManagementService interface {
	CreateUser(
		ctx context.Context,
		actorID uuid.UUID,
		actorRole domain.Role,
		input service.CreateUserInput,
	) (*domain.User, error)
	ListUsers(
		ctx context.Context,
		input service.ListUsersInput,
	) ([]domain.User, int64, error)
	UpdateUser(
		ctx context.Context,
		input service.UpdateUserInput,
	) (*domain.User, error)
	UpdateCompetencies(
		ctx context.Context,
		input service.UpdateCompetenciesInput,
	) (*domain.User, error)
}

// UserManagementHandler — HTTP-обработчики управления пользователями.
type UserManagementHandler struct {
	users UserManagementService
}

// NewUserManagementHandler создаёт обработчик управления пользователями.
func NewUserManagementHandler(users UserManagementService) *UserManagementHandler {
	return &UserManagementHandler{users: users}
}

type createUserRequest struct {
	LastName         string            `json:"last_name"`
	FirstName        string            `json:"first_name"`
	MiddleName       string            `json:"middle_name"`
	Email            string            `json:"email"`
	Phone            string            `json:"phone"`
	ClientType       domain.ClientType `json:"client_type"`
	OrganizationName string            `json:"organization_name"`
	INN              string            `json:"inn"`
	Password         string            `json:"password"`
	Role             domain.Role       `json:"role"`
	Sections         *[]string         `json:"sections"`
}

type updateUserRequest struct {
	LastName         *string            `json:"last_name"`
	FirstName        *string            `json:"first_name"`
	MiddleName       *string            `json:"middle_name"`
	Email            *string            `json:"email"`
	Phone            *string            `json:"phone"`
	ClientType       *domain.ClientType `json:"client_type"`
	OrganizationName *string            `json:"organization_name"`
	INN              *string            `json:"inn"`
	Role             *domain.Role       `json:"role"`
	IsActive         *bool              `json:"is_active"`
	Sections         *[]string          `json:"sections"`
}

type updateCompetenciesRequest struct {
	TaskTypeIDs []uuid.UUID `json:"task_type_ids"`
}

// CreateUser — создание клиента, менеджера или инженера.
func (h *UserManagementHandler) CreateUser(c *gin.Context) {
	if h.users == nil {
		response.Error(c, http.StatusServiceUnavailable, "not_configured", "Сервис пользователей недоступен")
		return
	}

	claims, ok := middleware.CurrentClaims(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "unauthorized", "Требуется авторизация")
		return
	}

	var request createUserRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_request", "Некорректный JSON")
		return
	}

	user, err := h.users.CreateUser(
		c.Request.Context(),
		claims.UserID,
		claims.Role,
		service.CreateUserInput{
			LastName:         request.LastName,
			FirstName:        request.FirstName,
			MiddleName:       request.MiddleName,
			Email:            request.Email,
			Phone:            request.Phone,
			ClientType:       request.ClientType,
			OrganizationName: request.OrganizationName,
			INN:              request.INN,
			Password:         request.Password,
			Role:             request.Role,
			Sections:         request.Sections,
		},
	)
	if err != nil {
		writeServiceError(c, err)
		return
	}

	response.JSON(c, http.StatusCreated, user)
}

// ListUsers — список пользователей с ролевой фильтрацией.
func (h *UserManagementHandler) ListUsers(c *gin.Context) {
	if h.users == nil {
		response.Error(c, http.StatusServiceUnavailable, "not_configured", "Сервис пользователей недоступен")
		return
	}

	claims, ok := middleware.CurrentClaims(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "unauthorized", "Требуется авторизация")
		return
	}

	var role *domain.Role
	if raw := strings.TrimSpace(c.Query("role")); raw != "" {
		parsed := domain.Role(raw)
		if !parsed.Valid() {
			response.Error(c, http.StatusBadRequest, "invalid_request", "Некорректная роль")
			return
		}
		role = &parsed
	}

	var taskTypeID *uuid.UUID
	if raw := strings.TrimSpace(c.Query("task_type_id")); raw != "" {
		parsed, err := uuid.Parse(raw)
		if err != nil {
			response.Error(c, http.StatusBadRequest, "invalid_request", "Некорректный task_type_id")
			return
		}
		taskTypeID = &parsed
	}

	var isActive *bool
	if raw := strings.TrimSpace(c.Query("is_active")); raw != "" {
		parsed, err := strconv.ParseBool(raw)
		if err != nil {
			response.Error(c, http.StatusBadRequest, "invalid_request", "is_active должен быть true или false")
			return
		}
		isActive = &parsed
	}

	page := 1
	if raw := strings.TrimSpace(c.Query("page")); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed < 1 {
			response.Error(c, http.StatusBadRequest, "invalid_request", "page должен быть положительным числом")
			return
		}
		page = parsed
	}

	limit := 20
	if raw := strings.TrimSpace(c.Query("limit")); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed < 1 || parsed > 100 {
			response.Error(c, http.StatusBadRequest, "invalid_request", "limit должен быть от 1 до 100")
			return
		}
		limit = parsed
	}

	users, total, err := h.users.ListUsers(c.Request.Context(), service.ListUsersInput{
		ActorID:    claims.UserID,
		ActorRole:  claims.Role,
		Role:       role,
		TaskTypeID: taskTypeID,
		IsActive:   isActive,
		Search:     c.Query("search"),
		Page: repository.Page{
			Offset: (page - 1) * limit,
			Limit:  limit,
		},
	})
	if err != nil {
		writeServiceError(c, err)
		return
	}
	if users == nil {
		users = []domain.User{}
	}

	response.JSON(c, http.StatusOK, gin.H{
		"items": users,
		"total": total,
		"page":  page,
		"limit": limit,
	})
}

// UpdateUser — изменение сотрудника администратором.
func (h *UserManagementHandler) UpdateUser(c *gin.Context) {
	if h.users == nil {
		response.Error(c, http.StatusServiceUnavailable, "not_configured", "Сервис пользователей недоступен")
		return
	}

	claims, ok := middleware.CurrentClaims(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "unauthorized", "Требуется авторизация")
		return
	}

	userID, err := uuid.Parse(c.Param("userID"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_request", "Некорректный идентификатор пользователя")
		return
	}

	var request updateUserRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_request", "Некорректный JSON")
		return
	}

	user, err := h.users.UpdateUser(c.Request.Context(), service.UpdateUserInput{
		ActorID:          claims.UserID,
		ActorRole:        claims.Role,
		UserID:           userID,
		LastName:         request.LastName,
		FirstName:        request.FirstName,
		MiddleName:       request.MiddleName,
		Email:            request.Email,
		Phone:            request.Phone,
		ClientType:       request.ClientType,
		OrganizationName: request.OrganizationName,
		INN:              request.INN,
		Role:             request.Role,
		IsActive:         request.IsActive,
		Sections:         request.Sections,
	})
	if err != nil {
		writeServiceError(c, err)
		return
	}

	response.JSON(c, http.StatusOK, user)
}

// UpdateCompetencies — замена набора типов задач инженера.
func (h *UserManagementHandler) UpdateCompetencies(c *gin.Context) {
	if h.users == nil {
		response.Error(c, http.StatusServiceUnavailable, "not_configured", "Сервис пользователей недоступен")
		return
	}

	claims, ok := middleware.CurrentClaims(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "unauthorized", "Требуется авторизация")
		return
	}

	userID, err := uuid.Parse(c.Param("userID"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_request", "Некорректный идентификатор пользователя")
		return
	}

	var request updateCompetenciesRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_request", "Некорректный JSON")
		return
	}
	if request.TaskTypeIDs == nil {
		response.Error(c, http.StatusUnprocessableEntity, "validation_error", "task_type_ids обязателен; для очистки передайте []")
		return
	}

	user, err := h.users.UpdateCompetencies(c.Request.Context(), service.UpdateCompetenciesInput{
		ActorID:     claims.UserID,
		ActorRole:   claims.Role,
		UserID:      userID,
		TaskTypeIDs: request.TaskTypeIDs,
	})
	if err != nil {
		writeServiceError(c, err)
		return
	}

	response.JSON(c, http.StatusOK, user)
}
