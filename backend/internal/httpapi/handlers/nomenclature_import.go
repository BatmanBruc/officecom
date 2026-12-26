package handlers

import (
	"context"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"officecom/backend/internal/httpapi/response"
	"officecom/backend/internal/importer"
)

// NomenclatureImportService запускает загрузку номенклатуры из 1С.
type NomenclatureImportService interface {
	Import(ctx context.Context) (importer.NomenclatureStats, error)
}

// NomenclatureImportHandler — HTTP-обработчики запуска загрузки номенклатуры.
type NomenclatureImportHandler struct {
	service NomenclatureImportService
}

// NewNomenclatureImportHandler создаёт обработчик.
func NewNomenclatureImportHandler(service NomenclatureImportService) *NomenclatureImportHandler {
	return &NomenclatureImportHandler{service: service}
}

// Import — POST /products/import-from-1c.
func (h *NomenclatureImportHandler) Import(c *gin.Context) {
	stats, err := h.service.Import(c.Request.Context())
	if err != nil {
		if errors.Is(err, importer.ErrNomenclatureImportInProgress) {
			response.Error(
				c,
				http.StatusConflict,
				"import_in_progress",
				"Загрузка номенклатуры уже выполняется",
			)
			return
		}
		response.Error(c, http.StatusBadGateway, "import_failed", err.Error())
		return
	}
	response.JSON(c, http.StatusOK, stats)
}
