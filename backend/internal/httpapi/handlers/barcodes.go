package handlers

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"

	"officecom/backend/internal/httpapi/response"
)

// BarcodeService генерирует штрихкоды.
type BarcodeService interface {
	Generate(ctx context.Context, entityType string) (string, string, error)
}

// BarcodeHandler — HTTP-обработчик генерации штрихкодов.
type BarcodeHandler struct {
	service BarcodeService
}

// NewBarcodeHandler создаёт обработчик.
func NewBarcodeHandler(service BarcodeService) *BarcodeHandler {
	return &BarcodeHandler{service: service}
}

type generateBarcodeRequest struct {
	EntityType string `json:"entity_type"`
	Type       string `json:"type"`
}

// Generate — POST /barcodes/generate.
func (h *BarcodeHandler) Generate(c *gin.Context) {
	if h.service == nil {
		response.Error(c, http.StatusNotImplemented, "not_implemented", "Генерация штрихкодов недоступна")
		return
	}
	var request generateBarcodeRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_request", "Некорректный JSON запроса")
		return
	}
	entityType := request.EntityType
	if entityType == "" {
		entityType = request.Type
	}
	code, kind, err := h.service.Generate(c.Request.Context(), entityType)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, gin.H{
		"barcode":     code,
		"entity_type": kind,
	})
}
