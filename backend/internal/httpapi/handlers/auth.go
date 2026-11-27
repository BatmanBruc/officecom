package handlers

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"officecom/backend/internal/domain"
	"officecom/backend/internal/httpapi/middleware"
	"officecom/backend/internal/httpapi/response"
	"officecom/backend/internal/service"
)

// AuthService — операции регистрации, сессий и паролей.
type AuthService interface {
	Register(ctx context.Context, input service.RegisterInput, meta service.RequestMeta) (*service.AuthSession, error)
	Login(ctx context.Context, input service.LoginInput, meta service.RequestMeta) (*service.AuthSession, error)
	Refresh(ctx context.Context, rawToken string, meta service.RequestMeta) (*service.AuthSession, error)
	Logout(ctx context.Context, rawToken string) error
	Me(ctx context.Context, userID uuid.UUID) (*domain.User, error)
	ChangePassword(ctx context.Context, userID uuid.UUID, currentPassword, newPassword string) error
	RequestPasswordReset(ctx context.Context, email string) (string, error)
	ResetPassword(ctx context.Context, rawToken, newPassword string) error
}

// AuthHandler — HTTP-обработчики auth-сценариев.
type AuthHandler struct {
	service AuthService
	debug   bool
}

// NewAuthHandler создаёт auth-обработчик. debug включает reset_token в ответе
// на запрос сброса пароля (только development).
func NewAuthHandler(authService AuthService, debug bool) *AuthHandler {
	return &AuthHandler{service: authService, debug: debug}
}

type registerRequest struct {
	LastName   string `json:"last_name"`
	FirstName  string `json:"first_name"`
	MiddleName string `json:"middle_name"`
	Email      string `json:"email"`
	Phone      string `json:"phone"`
	Password   string `json:"password"`
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type refreshRequest struct {
	RefreshToken string `json:"refresh_token"`
}

type logoutRequest struct {
	RefreshToken string `json:"refresh_token"`
}

type changePasswordRequest struct {
	CurrentPassword string `json:"current_password"`
	NewPassword     string `json:"new_password"`
}

type passwordResetRequest struct {
	Email string `json:"email"`
}

type passwordResetConfirmRequest struct {
	Token       string `json:"token"`
	NewPassword string `json:"new_password"`
}

// Register — регистрация клиента.
func (h *AuthHandler) Register(c *gin.Context) {
	if h.unavailable(c) {
		return
	}

	var request registerRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_request", "Некорректный JSON")
		return
	}

	session, err := h.service.Register(c.Request.Context(), service.RegisterInput{
		LastName:   request.LastName,
		FirstName:  request.FirstName,
		MiddleName: request.MiddleName,
		Email:      request.Email,
		Phone:      request.Phone,
		Password:   request.Password,
	}, requestMeta(c))
	if err != nil {
		writeServiceError(c, err)
		return
	}

	response.JSON(c, http.StatusCreated, session)
}

// Login — вход по email и паролю.
func (h *AuthHandler) Login(c *gin.Context) {
	if h.unavailable(c) {
		return
	}

	var request loginRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_request", "Некорректный JSON")
		return
	}

	session, err := h.service.Login(c.Request.Context(), service.LoginInput{
		Email:    request.Email,
		Password: request.Password,
	}, requestMeta(c))
	if err != nil {
		writeServiceError(c, err)
		return
	}

	response.JSON(c, http.StatusOK, session)
}

// Refresh — обновление сессии по refresh-токену.
func (h *AuthHandler) Refresh(c *gin.Context) {
	if h.unavailable(c) {
		return
	}

	var request refreshRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_request", "Некорректный JSON")
		return
	}

	session, err := h.service.Refresh(c.Request.Context(), request.RefreshToken, requestMeta(c))
	if err != nil {
		writeServiceError(c, err)
		return
	}

	response.JSON(c, http.StatusOK, session)
}

// Logout — отзыв refresh-токена.
func (h *AuthHandler) Logout(c *gin.Context) {
	if h.unavailable(c) {
		return
	}

	var request logoutRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_request", "Некорректный JSON")
		return
	}

	if err := h.service.Logout(c.Request.Context(), request.RefreshToken); err != nil {
		writeServiceError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// Me — текущий пользователь.
func (h *AuthHandler) Me(c *gin.Context) {
	if h.unavailable(c) {
		return
	}

	claims, ok := middleware.CurrentClaims(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "unauthorized", "Требуется авторизация")
		return
	}

	user, err := h.service.Me(c.Request.Context(), claims.UserID)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, user)
}

// ChangePassword — смена пароля авторизованного пользователя.
func (h *AuthHandler) ChangePassword(c *gin.Context) {
	if h.unavailable(c) {
		return
	}

	claims, ok := middleware.CurrentClaims(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "unauthorized", "Требуется авторизация")
		return
	}

	var request changePasswordRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_request", "Некорректный JSON")
		return
	}

	if err := h.service.ChangePassword(
		c.Request.Context(),
		claims.UserID,
		request.CurrentPassword,
		request.NewPassword,
	); err != nil {
		writeServiceError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// RequestPasswordReset — запрос ссылки/токена сброса пароля.
func (h *AuthHandler) RequestPasswordReset(c *gin.Context) {
	if h.unavailable(c) {
		return
	}

	var request passwordResetRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_request", "Некорректный JSON")
		return
	}

	token, err := h.service.RequestPasswordReset(c.Request.Context(), request.Email)
	if err != nil {
		writeServiceError(c, err)
		return
	}

	payload := gin.H{"message": "Если аккаунт существует, инструкция отправлена"}
	if h.debug && token != "" {
		payload["reset_token"] = token
	}
	response.JSON(c, http.StatusAccepted, payload)
}

// ResetPassword — установка нового пароля по токену.
func (h *AuthHandler) ResetPassword(c *gin.Context) {
	if h.unavailable(c) {
		return
	}

	var request passwordResetConfirmRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_request", "Некорректный JSON")
		return
	}

	if err := h.service.ResetPassword(c.Request.Context(), request.Token, request.NewPassword); err != nil {
		writeServiceError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *AuthHandler) unavailable(c *gin.Context) bool {
	if h.service == nil {
		response.Error(c, http.StatusServiceUnavailable, "not_configured", "Auth-сервис недоступен")
		return true
	}
	return false
}

func requestMeta(c *gin.Context) service.RequestMeta {
	return service.RequestMeta{
		UserAgent: c.Request.UserAgent(),
		IP:        c.ClientIP(),
	}
}
