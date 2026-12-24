package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"officecom/backend/internal/domain"
	"officecom/backend/internal/httpapi/response"
	"officecom/backend/internal/service"
)

// DictionaryService — операции со справочниками.
type DictionaryService interface {
	ListKinds(ctx context.Context) ([]domain.DictionaryKind, error)
	GetKind(ctx context.Context, id uint64) (*domain.DictionaryKind, error)
	CreateKind(ctx context.Context, input service.CreateDictionaryKindInput) (*domain.DictionaryKind, error)
	UpdateKind(ctx context.Context, input service.UpdateDictionaryKindInput) (*domain.DictionaryKind, error)
	ListItems(ctx context.Context, kindID uint64) ([]domain.DictionaryItem, error)
	CreateItem(ctx context.Context, input service.CreateDictionaryItemInput) (*domain.DictionaryItem, error)
	UpdateItem(ctx context.Context, input service.UpdateDictionaryItemInput) (*domain.DictionaryItem, error)
}

type DictionaryHandler struct {
	service DictionaryService
}

func NewDictionaryHandler(service DictionaryService) *DictionaryHandler {
	return &DictionaryHandler{service: service}
}

type createDictionaryKindRequest struct {
	Slug        string `json:"slug"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

type updateDictionaryKindRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	IsActive    *bool  `json:"is_active"`
}

func (h *DictionaryHandler) ListKinds(c *gin.Context) {
	items, err := h.service.ListKinds(c.Request.Context())
	if err != nil {
		writeServiceError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, gin.H{"items": items})
}

func (h *DictionaryHandler) GetKind(c *gin.Context) {
	id, ok := dictionaryIDParam(c, "dictionaryID")
	if !ok {
		return
	}
	item, err := h.service.GetKind(c.Request.Context(), id)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, item)
}

func (h *DictionaryHandler) CreateKind(c *gin.Context) {
	var request createDictionaryKindRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_request", "Некорректный JSON запроса")
		return
	}
	item, err := h.service.CreateKind(c.Request.Context(), service.CreateDictionaryKindInput{
		Slug:        request.Slug,
		Name:        request.Name,
		Description: request.Description,
	})
	if err != nil {
		writeServiceError(c, err)
		return
	}
	response.JSON(c, http.StatusCreated, item)
}

func (h *DictionaryHandler) UpdateKind(c *gin.Context) {
	id, ok := dictionaryIDParam(c, "dictionaryID")
	if !ok {
		return
	}
	var request updateDictionaryKindRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_request", "Некорректный JSON запроса")
		return
	}
	item, err := h.service.UpdateKind(c.Request.Context(), service.UpdateDictionaryKindInput{
		ID:          id,
		Name:        request.Name,
		Description: request.Description,
		IsActive:    request.IsActive,
	})
	if err != nil {
		writeServiceError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, item)
}

func (h *DictionaryHandler) ListItems(c *gin.Context) {
	kindID, ok := dictionaryIDParam(c, "dictionaryID")
	if !ok {
		return
	}
	items, err := h.service.ListItems(c.Request.Context(), kindID)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, gin.H{"items": items})
}

type createDictionaryItemRequest struct {
	Value     string  `json:"value"`
	Label     string  `json:"label"`
	ParentID  *uint64 `json:"parent_id"`
	SortOrder int     `json:"sort_order"`
	IsActive  *bool   `json:"is_active"`
}

func (h *DictionaryHandler) CreateItem(c *gin.Context) {
	kindID, ok := dictionaryIDParam(c, "dictionaryID")
	if !ok {
		return
	}
	var request createDictionaryItemRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_request", "Некорректный JSON запроса")
		return
	}
	isActive := true
	if request.IsActive != nil {
		isActive = *request.IsActive
	}
	item, err := h.service.CreateItem(c.Request.Context(), service.CreateDictionaryItemInput{
		KindID:    kindID,
		ParentID:  request.ParentID,
		Value:     request.Value,
		Label:     request.Label,
		SortOrder: request.SortOrder,
		IsActive:  isActive,
	})
	if err != nil {
		writeServiceError(c, err)
		return
	}
	response.JSON(c, http.StatusCreated, item)
}

type updateDictionaryItemRequest struct {
	Value     *string         `json:"value"`
	Label     *string         `json:"label"`
	ParentID  json.RawMessage `json:"parent_id"`
	SortOrder *int            `json:"sort_order"`
	IsActive  *bool           `json:"is_active"`
}

func (h *DictionaryHandler) UpdateItem(c *gin.Context) {
	kindID, ok := dictionaryIDParam(c, "dictionaryID")
	if !ok {
		return
	}
	itemID, ok := dictionaryIDParam(c, "itemID")
	if !ok {
		return
	}
	var request updateDictionaryItemRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_request", "Некорректный JSON запроса")
		return
	}
	parentIDSet := len(request.ParentID) > 0
	var parentID *uint64
	if parentIDSet && string(request.ParentID) != "null" {
		var value uint64
		if err := json.Unmarshal(request.ParentID, &value); err != nil || value == 0 {
			response.Error(c, http.StatusBadRequest, "invalid_request", "Некорректный parent_id")
			return
		}
		parentID = &value
	}
	if request.Value == nil && request.Label == nil && request.SortOrder == nil &&
		request.IsActive == nil && !parentIDSet {
		response.Error(c, http.StatusBadRequest, "invalid_request", "Нечего изменять")
		return
	}
	item, err := h.service.UpdateItem(c.Request.Context(), service.UpdateDictionaryItemInput{
		KindID:      kindID,
		ItemID:      itemID,
		ParentID:    parentID,
		ParentIDSet: parentIDSet,
		Value:       request.Value,
		Label:       request.Label,
		SortOrder:   request.SortOrder,
		IsActive:    request.IsActive,
	})
	if err != nil {
		writeServiceError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, item)
}

func dictionaryIDParam(c *gin.Context, name string) (uint64, bool) {
	value, err := strconv.ParseUint(c.Param(name), 10, 64)
	if err != nil || value == 0 {
		response.Error(c, http.StatusBadRequest, "invalid_request", "Некорректный идентификатор")
		return 0, false
	}
	return value, true
}
