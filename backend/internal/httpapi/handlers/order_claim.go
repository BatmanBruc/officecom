package handlers

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"officecom/backend/internal/domain"
	"officecom/backend/internal/httpapi/middleware"
	"officecom/backend/internal/httpapi/response"
	"officecom/backend/internal/service"
)

// OrderClaimService — операция взятия заказа менеджером на оформление.
type OrderClaimService interface {
	ClaimForProcessing(
		ctx context.Context,
		actorID uuid.UUID,
		role domain.Role,
		orderID uuid.UUID,
	) (*domain.Order, error)
}

// OrderHandler — обработчики заказов, подключённые к сервису.
type OrderHandler struct {
	orders OrderClaimService
}

// NewOrderHandler создаёт обработчик заказов.
func NewOrderHandler(orders OrderClaimService) *OrderHandler {
	return &OrderHandler{orders: orders}
}

// ClaimOrder — менеджер берёт заказ на оформление и становится ответственным.
func (h *OrderHandler) ClaimOrder(c *gin.Context) {
	if h.orders == nil {
		response.Error(c, http.StatusServiceUnavailable, "not_configured", "Сервис заказов недоступен")
		return
	}

	claims, ok := middleware.CurrentClaims(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "unauthorized", "Требуется авторизация")
		return
	}

	orderID, err := uuid.Parse(c.Param("orderID"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_request", "Некорректный идентификатор заказа")
		return
	}

	order, err := h.orders.ClaimForProcessing(
		c.Request.Context(),
		claims.UserID,
		claims.Role,
		orderID,
	)
	if err != nil {
		writeServiceError(c, err)
		return
	}

	response.JSON(c, http.StatusOK, order)
}

func writeServiceError(c *gin.Context, err error) {
	message := serviceErrorMessage(err)
	switch {
	case errors.Is(err, service.ErrValidation):
		response.Error(c, http.StatusUnprocessableEntity, "validation_error", message)
	case errors.Is(err, service.ErrUnauthorized):
		response.Error(c, http.StatusUnauthorized, "unauthorized", message)
	case errors.Is(err, service.ErrForbidden):
		response.Error(c, http.StatusForbidden, "forbidden", message)
	case errors.Is(err, service.ErrConflict):
		response.Error(c, http.StatusConflict, "conflict", message)
	case errors.Is(err, service.ErrNotFound):
		response.Error(c, http.StatusNotFound, "not_found", message)
	default:
		response.Error(c, http.StatusInternalServerError, "internal_error", "Внутренняя ошибка сервера")
	}
}

func serviceErrorMessage(err error) string {
	message := err.Error()
	for _, prefix := range []string{
		"service: validation: ",
		"service: unauthorized: ",
		"service: forbidden: ",
		"service: conflict: ",
		"service: not found: ",
	} {
		if strings.HasPrefix(message, prefix) {
			return strings.TrimPrefix(message, prefix)
		}
	}

	switch message {
	case "service: validation":
		return "Некорректные данные"
	case "service: unauthorized":
		return "Неверные учётные данные или сессия истекла"
	case "service: forbidden":
		return "Действие запрещено"
	case "service: conflict":
		return "Действие конфликтует с текущим состоянием"
	case "service: not found":
		return "Ресурс не найден"
	default:
		return message
	}
}
