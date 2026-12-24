package handlers

import (
	"context"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"officecom/backend/internal/domain"
	"officecom/backend/internal/httpapi/response"
)

// CashRegisterModelService — поиск по справочнику моделей ККТ.
type CashRegisterModelService interface {
	List(ctx context.Context, search string, limit int) ([]domain.CashRegisterModel, int64, error)
}

// CashRegisterModelHandler — HTTP-обработчики справочника моделей ККТ.
type CashRegisterModelHandler struct {
	service CashRegisterModelService
}

// NewCashRegisterModelHandler создаёт обработчик справочника моделей ККТ.
func NewCashRegisterModelHandler(service CashRegisterModelService) *CashRegisterModelHandler {
	return &CashRegisterModelHandler{service: service}
}

// List возвращает модели ККТ с поиском и ограничением количества.
func (h *CashRegisterModelHandler) List(c *gin.Context) {
	limit := 4
	if raw := c.Query("limit"); raw != "" {
		if value, err := strconv.Atoi(raw); err == nil && value > 0 {
			limit = value
		}
	}
	items, total, err := h.service.List(c.Request.Context(), c.Query("search"), limit)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, gin.H{"items": items, "total": total})
}
