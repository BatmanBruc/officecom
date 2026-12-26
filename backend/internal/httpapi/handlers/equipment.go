package handlers

import (
	"context"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"officecom/backend/internal/domain"
	"officecom/backend/internal/httpapi/response"
	"officecom/backend/internal/repository"
	"officecom/backend/internal/service"
)

// EquipmentService — операции подсистемы номенклатуры оборудования.
type EquipmentService interface {
	CreateType(ctx context.Context, input service.CreateEquipmentTypeInput) (*domain.EquipmentType, error)
	UpdateType(ctx context.Context, input service.UpdateEquipmentTypeInput) (*domain.EquipmentType, error)
	ListTypes(ctx context.Context) ([]domain.EquipmentType, error)
	GetType(ctx context.Context, id uint64) (*domain.EquipmentType, error)
	CreateField(ctx context.Context, input service.CreateEquipmentFieldInput) (*domain.EquipmentTypeField, error)
	UpdateField(ctx context.Context, input service.UpdateEquipmentFieldInput) (*domain.EquipmentTypeField, error)
	DeleteField(ctx context.Context, fieldID uint64) error
	CreateOption(ctx context.Context, input service.CreateEquipmentOptionInput) (*domain.EquipmentFieldOption, error)
	ListOptions(ctx context.Context, fieldID uint64, activeOnly bool) ([]domain.EquipmentFieldOption, error)
	CreateEquipment(ctx context.Context, input service.EquipmentInput) (*domain.Equipment, error)
	UpdateEquipment(ctx context.Context, id uint64, input service.UpdateEquipmentInput) (*domain.Equipment, error)
	GetEquipment(ctx context.Context, id uint64) (*domain.Equipment, error)
	ListEquipment(ctx context.Context, filter repository.EquipmentFilter) ([]domain.Equipment, int64, error)
	ListEquipmentExemplars(
		ctx context.Context,
		filter repository.EquipmentExemplarFilter,
	) ([]domain.EquipmentExemplar, error)
	CreateEquipmentExemplar(
		ctx context.Context,
		input service.CreateEquipmentExemplarInput,
	) (*domain.EquipmentExemplar, error)
	GetEquipmentExemplar(ctx context.Context, id uint64) (*domain.EquipmentExemplar, error)
	UpdateEquipmentExemplar(
		ctx context.Context,
		input service.UpdateEquipmentExemplarInput,
	) (*domain.EquipmentExemplar, error)
	DeleteEquipmentExemplar(ctx context.Context, id uint64) error
}

// EquipmentHandler — HTTP-обработчики номенклатуры.
type EquipmentHandler struct {
	service EquipmentService
}

// NewEquipmentHandler создаёт обработчик номенклатуры.
func NewEquipmentHandler(equipmentService EquipmentService) *EquipmentHandler {
	return &EquipmentHandler{service: equipmentService}
}

type createEquipmentTypeRequest struct {
	Code        string `json:"code"`
	Name        string `json:"name"`
	Description string `json:"description"`
	ExternalID  string `json:"external_id"`
}

func (h *EquipmentHandler) CreateType(c *gin.Context) {
	var request createEquipmentTypeRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_request", "Некорректный JSON запроса")
		return
	}
	item, err := h.service.CreateType(c.Request.Context(), service.CreateEquipmentTypeInput{
		Code: request.Code, Name: request.Name, Description: request.Description,
		ExternalID: request.ExternalID,
	})
	if err != nil {
		writeServiceError(c, err)
		return
	}
	response.JSON(c, http.StatusCreated, item)
}

type updateEquipmentTypeRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	ExternalID  string `json:"external_id"`
}

func (h *EquipmentHandler) UpdateType(c *gin.Context) {
	id, ok := equipmentIDParam(c, "typeID")
	if !ok {
		return
	}
	var request updateEquipmentTypeRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_request", "Некорректный JSON запроса")
		return
	}
	item, err := h.service.UpdateType(c.Request.Context(), service.UpdateEquipmentTypeInput{
		ID: id, Name: request.Name, Description: request.Description,
		ExternalID: request.ExternalID,
	})
	if err != nil {
		writeServiceError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, item)
}

func (h *EquipmentHandler) ListTypes(c *gin.Context) {
	items, err := h.service.ListTypes(c.Request.Context())
	if err != nil {
		writeServiceError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, gin.H{"items": items})
}

func (h *EquipmentHandler) GetType(c *gin.Context) {
	id, ok := equipmentIDParam(c, "typeID")
	if !ok {
		return
	}
	item, err := h.service.GetType(c.Request.Context(), id)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, item)
}

type createEquipmentFieldRequest struct {
	FieldKey         string  `json:"field_key"`
	Label            string  `json:"label"`
	DataType         string  `json:"data_type"`
	Scope            string  `json:"scope"`
	OptionsKind      string  `json:"options_kind"`
	Required         bool    `json:"required"`
	AllowCustom      *bool   `json:"allow_custom"`
	SortOrder        int     `json:"sort_order"`
	DependsOnFieldID *uint64 `json:"depends_on_field_id"`
}

func (h *EquipmentHandler) CreateField(c *gin.Context) {
	typeID, ok := equipmentIDParam(c, "typeID")
	if !ok {
		return
	}
	var request createEquipmentFieldRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_request", "Некорректный JSON запроса")
		return
	}
	allowCustom := true
	if request.AllowCustom != nil {
		allowCustom = *request.AllowCustom
	}
	item, err := h.service.CreateField(c.Request.Context(), service.CreateEquipmentFieldInput{
		TypeID:           typeID,
		FieldKey:         request.FieldKey,
		Label:            request.Label,
		DataType:         request.DataType,
		Scope:            request.Scope,
		OptionsKind:      request.OptionsKind,
		Required:         request.Required,
		AllowCustom:      allowCustom,
		SortOrder:        request.SortOrder,
		DependsOnFieldID: request.DependsOnFieldID,
	})
	if err != nil {
		writeServiceError(c, err)
		return
	}
	response.JSON(c, http.StatusCreated, item)
}

type updateEquipmentFieldRequest struct {
	IsActive    *bool   `json:"is_active"`
	Scope       *string `json:"scope"`
	OptionsKind *string `json:"options_kind"`
}

func (h *EquipmentHandler) UpdateField(c *gin.Context) {
	fieldID, ok := equipmentIDParam(c, "fieldID")
	if !ok {
		return
	}
	var request updateEquipmentFieldRequest
	if err := c.ShouldBindJSON(&request); err != nil ||
		(request.IsActive == nil && request.Scope == nil && request.OptionsKind == nil) {
		response.Error(c, http.StatusBadRequest, "invalid_request", "Укажите is_active, scope или options_kind")
		return
	}
	item, err := h.service.UpdateField(c.Request.Context(), service.UpdateEquipmentFieldInput{
		FieldID:     fieldID,
		IsActive:    request.IsActive,
		Scope:       request.Scope,
		OptionsKind: request.OptionsKind,
	})
	if err != nil {
		writeServiceError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, item)
}

func (h *EquipmentHandler) DeleteField(c *gin.Context) {
	fieldID, ok := equipmentIDParam(c, "fieldID")
	if !ok {
		return
	}
	if err := h.service.DeleteField(c.Request.Context(), fieldID); err != nil {
		writeServiceError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

type createEquipmentOptionRequest struct {
	ParentID  *uint64      `json:"parent_id"`
	Value     string       `json:"value"`
	Label     string       `json:"label"`
	SortOrder int          `json:"sort_order"`
	Meta      domain.JSONB `json:"meta"`
}

func (h *EquipmentHandler) CreateOption(c *gin.Context) {
	fieldID, ok := equipmentIDParam(c, "fieldID")
	if !ok {
		return
	}
	var request createEquipmentOptionRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_request", "Некорректный JSON запроса")
		return
	}
	item, err := h.service.CreateOption(c.Request.Context(), service.CreateEquipmentOptionInput{
		FieldID:   fieldID,
		ParentID:  request.ParentID,
		Value:     request.Value,
		Label:     request.Label,
		SortOrder: request.SortOrder,
		Meta:      request.Meta,
	})
	if err != nil {
		writeServiceError(c, err)
		return
	}
	response.JSON(c, http.StatusCreated, item)
}

func (h *EquipmentHandler) ListOptions(c *gin.Context) {
	fieldID, ok := equipmentIDParam(c, "fieldID")
	if !ok {
		return
	}
	activeOnly := c.Query("active") != "false"
	items, err := h.service.ListOptions(c.Request.Context(), fieldID, activeOnly)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, gin.H{"items": items})
}

type equipmentRequest struct {
	TypeID     uint64         `json:"type_id"`
	Name       string         `json:"name"`
	Barcode    string         `json:"barcode"`
	OwnerType  string         `json:"owner_type"`
	SalePrice  float64        `json:"sale_price"`
	Attributes map[string]any `json:"attributes"`
}

func (h *EquipmentHandler) Create(c *gin.Context) {
	var request equipmentRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_request", "Некорректный JSON запроса")
		return
	}
	item, err := h.service.CreateEquipment(c.Request.Context(), service.EquipmentInput{
		TypeID: request.TypeID, Name: request.Name, Barcode: request.Barcode,
		OwnerType: domain.EquipmentOwnerType(request.OwnerType), SalePrice: request.SalePrice,
		Attributes: request.Attributes,
	})
	if err != nil {
		writeServiceError(c, err)
		return
	}
	response.JSON(c, http.StatusCreated, item)
}

type updateEquipmentRequest struct {
	TypeID     *uint64         `json:"type_id"`
	Name       *string         `json:"name"`
	Barcode    *string         `json:"barcode"`
	OwnerType  *string         `json:"owner_type"`
	SalePrice  *float64        `json:"sale_price"`
	Attributes *map[string]any `json:"attributes"`
}

func ownerTypePtr(value *string) *domain.EquipmentOwnerType {
	if value == nil {
		return nil
	}
	ownerType := domain.EquipmentOwnerType(*value)
	return &ownerType
}

func (h *EquipmentHandler) Update(c *gin.Context) {
	id, ok := equipmentIDParam(c, "equipmentID")
	if !ok {
		return
	}
	var request updateEquipmentRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_request", "Некорректный JSON запроса")
		return
	}
	item, err := h.service.UpdateEquipment(c.Request.Context(), id, service.UpdateEquipmentInput{
		TypeID: request.TypeID, Name: request.Name, Barcode: request.Barcode,
		OwnerType: ownerTypePtr(request.OwnerType), SalePrice: request.SalePrice,
		Attributes: request.Attributes,
	})
	if err != nil {
		writeServiceError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, item)
}

func (h *EquipmentHandler) Get(c *gin.Context) {
	id, ok := equipmentIDParam(c, "equipmentID")
	if !ok {
		return
	}
	item, err := h.service.GetEquipment(c.Request.Context(), id)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, item)
}

func (h *EquipmentHandler) List(c *gin.Context) {
	page, pageNumber, limit, ok := parseListPagination(c)
	if !ok {
		return
	}
	var typeID *uint64
	if raw := c.Query("type_id"); raw != "" {
		value, err := strconv.ParseUint(raw, 10, 64)
		if err != nil {
			response.Error(c, http.StatusBadRequest, "invalid_request", "type_id должен быть числом")
			return
		}
		typeID = &value
	}
	items, total, err := h.service.ListEquipment(c.Request.Context(), repository.EquipmentFilter{
		TypeID: typeID,
		Search: c.Query("search"),
		Page:   page,
	})
	if err != nil {
		writeServiceError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, gin.H{
		"items": items, "total": total, "page": pageNumber, "limit": limit,
	})
}

func (h *EquipmentHandler) ListExemplars(c *gin.Context) {
	filter := repository.EquipmentExemplarFilter{
		Search: strings.TrimSpace(c.Query("search")),
	}
	if raw := strings.TrimSpace(c.Query("type_id")); raw != "" {
		value, err := strconv.ParseUint(raw, 10, 64)
		if err != nil {
			response.Error(c, http.StatusBadRequest, "invalid_request", "type_id должен быть числом")
			return
		}
		filter.TypeID = &value
	}
	if raw := strings.TrimSpace(c.Query("limit")); raw != "" {
		value, err := strconv.Atoi(raw)
		if err != nil || value <= 0 {
			response.Error(c, http.StatusBadRequest, "invalid_request", "limit должен быть положительным числом")
			return
		}
		filter.Limit = value
	}
	items, err := h.service.ListEquipmentExemplars(c.Request.Context(), filter)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, gin.H{"items": items})
}

type createEquipmentExemplarRequest struct {
	TypeID     uint64         `json:"type_id"`
	Name       string         `json:"name"`
	Attributes map[string]any `json:"attributes"`
}

func (h *EquipmentHandler) CreateExemplar(c *gin.Context) {
	var request createEquipmentExemplarRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_request", "Некорректный JSON запроса")
		return
	}
	item, err := h.service.CreateEquipmentExemplar(
		c.Request.Context(),
		service.CreateEquipmentExemplarInput{
			TypeID:     request.TypeID,
			Name:       request.Name,
			Attributes: request.Attributes,
		},
	)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	response.JSON(c, http.StatusCreated, item)
}

func (h *EquipmentHandler) GetExemplar(c *gin.Context) {
	id, ok := equipmentIDParam(c, "exemplarID")
	if !ok {
		return
	}
	item, err := h.service.GetEquipmentExemplar(c.Request.Context(), id)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, item)
}

type updateEquipmentExemplarRequest struct {
	TypeID     *uint64         `json:"type_id"`
	Name       *string         `json:"name"`
	Attributes *map[string]any `json:"attributes"`
}

func (h *EquipmentHandler) UpdateExemplar(c *gin.Context) {
	id, ok := equipmentIDParam(c, "exemplarID")
	if !ok {
		return
	}
	var request updateEquipmentExemplarRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_request", "Некорректный JSON запроса")
		return
	}
	item, err := h.service.UpdateEquipmentExemplar(
		c.Request.Context(),
		service.UpdateEquipmentExemplarInput{
			ID:         id,
			TypeID:     request.TypeID,
			Name:       request.Name,
			Attributes: request.Attributes,
		},
	)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, item)
}

func (h *EquipmentHandler) DeleteExemplar(c *gin.Context) {
	id, ok := equipmentIDParam(c, "exemplarID")
	if !ok {
		return
	}
	if err := h.service.DeleteEquipmentExemplar(c.Request.Context(), id); err != nil {
		writeServiceError(c, err)
		return
	}
	response.JSON(c, http.StatusNoContent, nil)
}

func equipmentIDParam(c *gin.Context, name string) (uint64, bool) {
	value, err := strconv.ParseUint(c.Param(name), 10, 64)
	if err != nil || value == 0 {
		response.Error(c, http.StatusBadRequest, "invalid_request", name+" должен быть числом")
		return 0, false
	}
	return value, true
}
