package handlers

import (
	"context"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"officecom/backend/internal/domain"
	"officecom/backend/internal/httpapi/response"
	"officecom/backend/internal/repository"
	"officecom/backend/internal/service"
)

// ClientEquipmentService — операции с оборудованием клиентов.
type ClientEquipmentService interface {
	Create(ctx context.Context, input service.CreateClientEquipmentInput) (*domain.ClientEquipment, error)
	Update(ctx context.Context, id uint64, input service.UpdateClientEquipmentInput) (*domain.ClientEquipment, error)
	List(ctx context.Context, filter repository.ClientEquipmentFilter) ([]domain.ClientEquipment, int64, error)
	Get(ctx context.Context, id uint64) (*domain.ClientEquipment, error)
	Delete(ctx context.Context, id uint64) error
}

// ClientEquipmentHandler — HTTP-обработчики оборудования клиентов.
type ClientEquipmentHandler struct {
	service ClientEquipmentService
}

// NewClientEquipmentHandler создаёт обработчик.
func NewClientEquipmentHandler(itemService ClientEquipmentService) *ClientEquipmentHandler {
	return &ClientEquipmentHandler{service: itemService}
}

type createClientEquipmentRequest struct {
	Name        string     `json:"name"`
	Barcode     string     `json:"barcode"`
	EquipmentID uint64     `json:"equipment_id"`
	ClientID    *uuid.UUID `json:"client_id"`
	ClientName  string     `json:"client_name"`
	ClientPhone string     `json:"client_phone"`
}

func (h *ClientEquipmentHandler) Create(c *gin.Context) {
	var request createClientEquipmentRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_request", "Некорректный JSON запроса")
		return
	}
	item, err := h.service.Create(c.Request.Context(), service.CreateClientEquipmentInput{
		Name:        request.Name,
		Barcode:     request.Barcode,
		EquipmentID: request.EquipmentID,
		ClientID:    request.ClientID,
		ClientName:  request.ClientName,
		ClientPhone: request.ClientPhone,
	})
	if err != nil {
		writeServiceError(c, err)
		return
	}
	response.JSON(c, http.StatusCreated, item)
}

type updateClientEquipmentRequest struct {
	ClientID *uuid.UUID `json:"client_id"`
}

// Update — PATCH /client-equipment/:clientEquipmentID.
func (h *ClientEquipmentHandler) Update(c *gin.Context) {
	id, ok := equipmentIDParam(c, "clientEquipmentID")
	if !ok {
		return
	}
	var request updateClientEquipmentRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_request", "Некорректный JSON запроса")
		return
	}
	item, err := h.service.Update(c.Request.Context(), id, service.UpdateClientEquipmentInput{
		ClientID: request.ClientID,
	})
	if err != nil {
		writeServiceError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, item)
}

func (h *ClientEquipmentHandler) List(c *gin.Context) {
	page, pageNumber, limit, ok := parseListPagination(c)
	if !ok {
		return
	}
	filter := repository.ClientEquipmentFilter{
		Search: strings.TrimSpace(c.Query("search")),
		Page:   page,
	}
	if raw := c.Query("client_id"); raw != "" {
		clientID, err := uuid.Parse(raw)
		if err != nil {
			response.Error(c, http.StatusBadRequest, "invalid_request", "client_id должен быть UUID")
			return
		}
		filter.ClientID = &clientID
	}
	if raw := c.Query("equipment_id"); raw != "" {
		equipmentID, err := strconv.ParseUint(raw, 10, 64)
		if err != nil {
			response.Error(c, http.StatusBadRequest, "invalid_request", "equipment_id должен быть числом")
			return
		}
		filter.EquipmentID = &equipmentID
	}
	items, total, err := h.service.List(c.Request.Context(), filter)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, gin.H{
		"items": items, "total": total, "page": pageNumber, "limit": limit,
	})
}

func (h *ClientEquipmentHandler) Get(c *gin.Context) {
	id, ok := equipmentIDParam(c, "clientEquipmentID")
	if !ok {
		return
	}
	item, err := h.service.Get(c.Request.Context(), id)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, item)
}

func (h *ClientEquipmentHandler) Delete(c *gin.Context) {
	id, ok := equipmentIDParam(c, "clientEquipmentID")
	if !ok {
		return
	}
	if err := h.service.Delete(c.Request.Context(), id); err != nil {
		writeServiceError(c, err)
		return
	}
	response.JSON(c, http.StatusNoContent, nil)
}
