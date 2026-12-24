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

// CatalogService — операции каталога услуг.
type CatalogService interface {
	ListServices(ctx context.Context, input service.ListServicesInput) ([]domain.Service, int64, error)
	GetService(ctx context.Context, role domain.Role, serviceID uuid.UUID) (*domain.Service, error)
	CreateService(ctx context.Context, input service.CreateServiceInput) (*domain.Service, error)
	UpdateService(ctx context.Context, input service.UpdateServiceInput) (*domain.Service, error)
}

// CatalogHandler — HTTP-обработчики каталога.
type CatalogHandler struct {
	services CatalogService
}

// NewCatalogHandler создаёт обработчик каталога.
func NewCatalogHandler(services CatalogService) *CatalogHandler {
	return &CatalogHandler{services: services}
}

type createServiceRequest struct {
	Slug            string                `json:"slug"`
	Name            string                `json:"name"`
	Description     string                `json:"description"`
	TechnicalDocURL string                `json:"technical_doc_url"`
	ExternalID      string                `json:"external_id"`
	BasePrice       float64               `json:"base_price"`
	WithoutPrice    bool                  `json:"without_price"`
	Currency        string                `json:"currency"`
	EquipmentTypeID *uint64               `json:"equipment_type_id"`
	Options         domain.ServiceOptions `json:"options"`
	IsActive        *bool                 `json:"is_active"`
	SortOrder       int                   `json:"sort_order"`
}

type updateServiceRequest struct {
	Slug            *string                `json:"slug"`
	Name            *string                `json:"name"`
	Description     *string                `json:"description"`
	TechnicalDocURL *string                `json:"technical_doc_url"`
	ExternalID      *string                `json:"external_id"`
	BasePrice       *float64               `json:"base_price"`
	WithoutPrice    *bool                  `json:"without_price"`
	Currency        *string                `json:"currency"`
	EquipmentTypeID *uint64                `json:"equipment_type_id"`
	Options         *domain.ServiceOptions `json:"options"`
	IsActive        *bool                  `json:"is_active"`
	SortOrder       *int                   `json:"sort_order"`
}

// List — GET /services.
func (h *CatalogHandler) List(c *gin.Context) {
	if h.unavailable(c) {
		return
	}
	claims, ok := middleware.CurrentClaims(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "unauthorized", "Требуется авторизация")
		return
	}

	includeInactive := false
	if raw := strings.TrimSpace(c.Query("include_inactive")); raw != "" {
		parsed, err := strconv.ParseBool(raw)
		if err != nil {
			response.Error(c, http.StatusBadRequest, "invalid_request", "include_inactive должен быть true или false")
			return
		}
		includeInactive = parsed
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

	services, _, err := h.services.ListServices(c.Request.Context(), service.ListServicesInput{
		ActorRole:       claims.Role,
		IncludeInactive: includeInactive,
		Search:          c.Query("search"),
		Page: repository.Page{
			Offset: (page - 1) * limit,
			Limit:  limit,
		},
	})
	if err != nil {
		writeServiceError(c, err)
		return
	}
	if services == nil {
		services = []domain.Service{}
	}

	// Каталог отдаётся массивом: так его ожидают клиентские API-клиенты.
	// Пагинация остаётся доступной через page/limit.
	response.JSON(c, http.StatusOK, services)
}

// Get — GET /services/:serviceID.
func (h *CatalogHandler) Get(c *gin.Context) {
	if h.unavailable(c) {
		return
	}
	claims, ok := middleware.CurrentClaims(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "unauthorized", "Требуется авторизация")
		return
	}
	serviceID, ok := serviceIDParam(c)
	if !ok {
		return
	}

	item, err := h.services.GetService(c.Request.Context(), claims.Role, serviceID)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, item)
}

// Create — POST /services.
func (h *CatalogHandler) Create(c *gin.Context) {
	if h.unavailable(c) {
		return
	}
	claims, ok := middleware.CurrentClaims(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "unauthorized", "Требуется авторизация")
		return
	}

	var request createServiceRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_request", "Некорректный JSON")
		return
	}

	item, err := h.services.CreateService(c.Request.Context(), service.CreateServiceInput{
		ActorRole:       claims.Role,
		Slug:            request.Slug,
		Name:            request.Name,
		Description:     request.Description,
		TechnicalDocURL: request.TechnicalDocURL,
		ExternalID:      request.ExternalID,
		BasePrice:       request.BasePrice,
		WithoutPrice:    request.WithoutPrice,
		Currency:        request.Currency,
		EquipmentTypeID: request.EquipmentTypeID,
		Options:         request.Options,
		IsActive:        request.IsActive,
		SortOrder:       request.SortOrder,
	})
	if err != nil {
		writeServiceError(c, err)
		return
	}
	response.JSON(c, http.StatusCreated, item)
}

// Update — PATCH /services/:serviceID.
func (h *CatalogHandler) Update(c *gin.Context) {
	if h.unavailable(c) {
		return
	}
	claims, ok := middleware.CurrentClaims(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "unauthorized", "Требуется авторизация")
		return
	}
	serviceID, ok := serviceIDParam(c)
	if !ok {
		return
	}

	var request updateServiceRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_request", "Некорректный JSON")
		return
	}

	item, err := h.services.UpdateService(c.Request.Context(), service.UpdateServiceInput{
		ActorRole:       claims.Role,
		ServiceID:       serviceID,
		Slug:            request.Slug,
		Name:            request.Name,
		Description:     request.Description,
		TechnicalDocURL: request.TechnicalDocURL,
		ExternalID:      request.ExternalID,
		BasePrice:       request.BasePrice,
		WithoutPrice:    request.WithoutPrice,
		Currency:        request.Currency,
		EquipmentTypeID: request.EquipmentTypeID,
		Options:         request.Options,
		IsActive:        request.IsActive,
		SortOrder:       request.SortOrder,
	})
	if err != nil {
		writeServiceError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, item)
}

func (h *CatalogHandler) unavailable(c *gin.Context) bool {
	if h.services == nil {
		response.Error(c, http.StatusServiceUnavailable, "not_configured", "Сервис каталога недоступен")
		return true
	}
	return false
}

func serviceIDParam(c *gin.Context) (uuid.UUID, bool) {
	serviceID, err := uuid.Parse(c.Param("serviceID"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_request", "Некорректный идентификатор услуги")
		return uuid.Nil, false
	}
	return serviceID, true
}
