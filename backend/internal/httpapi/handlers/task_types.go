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
	"officecom/backend/internal/service"
)

// TaskTypeManagementService — операции с шаблонами задач.
type TaskTypeManagementService interface {
	List(ctx context.Context, role domain.Role, includeInactive bool) ([]domain.TaskType, error)
	Get(ctx context.Context, role domain.Role, id uuid.UUID) (*domain.TaskType, error)
	Create(ctx context.Context, role domain.Role, input domain.TaskType) (*domain.TaskType, error)
	Update(ctx context.Context, role domain.Role, id uuid.UUID, input domain.TaskType) (*domain.TaskType, error)
	UpdateMeta(ctx context.Context, role domain.Role, id uuid.UUID, input service.UpdateTaskTypeMetaInput) (*domain.TaskType, error)
	Delete(ctx context.Context, role domain.Role, id uuid.UUID) error
	CreateField(ctx context.Context, role domain.Role, taskTypeID uuid.UUID, input service.CreateTaskTypeFieldInput) (*domain.TaskTypeField, error)
	SetFieldActive(ctx context.Context, role domain.Role, taskTypeID, fieldID uuid.UUID, active bool) error
	CreateFieldOption(ctx context.Context, role domain.Role, taskTypeID, fieldID uuid.UUID, input service.CreateTaskTypeFieldOptionInput) (*domain.TaskTypeFieldOption, error)
	AttachService(ctx context.Context, role domain.Role, taskTypeID, serviceID uuid.UUID, groupID *uuid.UUID) (*domain.TaskTypeService, error)
	DetachService(ctx context.Context, role domain.Role, taskTypeID, taskTypeServiceID uuid.UUID) error
	AttachProduct(ctx context.Context, role domain.Role, taskTypeID, productID uuid.UUID) (*domain.TaskTypeProduct, error)
	DetachProduct(ctx context.Context, role domain.Role, taskTypeID, taskTypeProductID uuid.UUID) error
	AttachEquipment(ctx context.Context, role domain.Role, taskTypeID uuid.UUID, input service.AttachEquipmentInput) (*domain.TaskTypeEquipment, error)
	DetachEquipment(ctx context.Context, role domain.Role, taskTypeID, equipmentID uuid.UUID) error
}

// TaskTypeHandler — HTTP-обработчики типов задач.
type TaskTypeHandler struct {
	types TaskTypeManagementService
}

// NewTaskTypeHandler создаёт обработчик.
func NewTaskTypeHandler(types TaskTypeManagementService) *TaskTypeHandler {
	return &TaskTypeHandler{types: types}
}

func (h *TaskTypeHandler) List(c *gin.Context) {
	claims, ok := middleware.CurrentClaims(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "unauthorized", "Требуется авторизация")
		return
	}
	includeInactive, _ := strconv.ParseBool(strings.TrimSpace(c.Query("include_inactive")))
	items, err := h.types.List(c.Request.Context(), claims.Role, includeInactive)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, gin.H{"items": items})
}

func (h *TaskTypeHandler) Get(c *gin.Context) {
	claims, ok := middleware.CurrentClaims(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "unauthorized", "Требуется авторизация")
		return
	}
	id, err := uuid.Parse(c.Param("taskTypeID"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_request", "taskTypeID должен быть UUID")
		return
	}
	item, err := h.types.Get(c.Request.Context(), claims.Role, id)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, item)
}

func (h *TaskTypeHandler) Create(c *gin.Context) {
	claims, ok := middleware.CurrentClaims(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "unauthorized", "Требуется авторизация")
		return
	}
	var input domain.TaskType
	if err := c.ShouldBindJSON(&input); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_request", "Некорректный JSON запроса")
		return
	}
	item, err := h.types.Create(c.Request.Context(), claims.Role, input)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	response.JSON(c, http.StatusCreated, item)
}

func (h *TaskTypeHandler) Update(c *gin.Context) {
	claims, ok := middleware.CurrentClaims(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "unauthorized", "Требуется авторизация")
		return
	}
	id, err := uuid.Parse(c.Param("taskTypeID"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_request", "taskTypeID должен быть UUID")
		return
	}
	var input domain.TaskType
	if err := c.ShouldBindJSON(&input); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_request", "Некорректный JSON запроса")
		return
	}
	item, err := h.types.Update(c.Request.Context(), claims.Role, id, input)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, item)
}

type updateTaskTypeMetaRequest struct {
	Code        string `json:"code"`
	Name        string `json:"name"`
	Description string `json:"description"`
	IsActive    bool   `json:"is_active"`
}

// UpdateMeta — PATCH /task-types/:taskTypeID/meta.
func (h *TaskTypeHandler) UpdateMeta(c *gin.Context) {
	claims, ok := middleware.CurrentClaims(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "unauthorized", "Требуется авторизация")
		return
	}
	id, err := uuid.Parse(c.Param("taskTypeID"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_request", "taskTypeID должен быть UUID")
		return
	}
	var request updateTaskTypeMetaRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_request", "Некорректный JSON запроса")
		return
	}
	item, err := h.types.UpdateMeta(c.Request.Context(), claims.Role, id, service.UpdateTaskTypeMetaInput{
		Code:        request.Code,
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

// Delete — DELETE /task-types/:taskTypeID.
func (h *TaskTypeHandler) Delete(c *gin.Context) {
	claims, ok := middleware.CurrentClaims(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "unauthorized", "Требуется авторизация")
		return
	}
	id, err := uuid.Parse(c.Param("taskTypeID"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_request", "taskTypeID должен быть UUID")
		return
	}
	if err := h.types.Delete(c.Request.Context(), claims.Role, id); err != nil {
		writeServiceError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

type createTaskTypeFieldRequest struct {
	FieldKey  string `json:"field_key"`
	Label     string `json:"label"`
	DataType  string `json:"data_type"`
	Required  bool   `json:"required"`
	SortOrder int    `json:"sort_order"`
	Options   []struct {
		Value     string `json:"value"`
		Label     string `json:"label"`
		SortOrder int    `json:"sort_order"`
	} `json:"options"`
}

// CreateField — POST /task-types/:taskTypeID/fields.
func (h *TaskTypeHandler) CreateField(c *gin.Context) {
	claims, ok := middleware.CurrentClaims(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "unauthorized", "Требуется авторизация")
		return
	}
	id, err := uuid.Parse(c.Param("taskTypeID"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_request", "taskTypeID должен быть UUID")
		return
	}
	var request createTaskTypeFieldRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_request", "Некорректный JSON запроса")
		return
	}
	options := make([]service.CreateTaskTypeFieldOptionInput, 0, len(request.Options))
	for _, item := range request.Options {
		options = append(options, service.CreateTaskTypeFieldOptionInput{
			Value:     item.Value,
			Label:     item.Label,
			SortOrder: item.SortOrder,
		})
	}
	field, err := h.types.CreateField(c.Request.Context(), claims.Role, id, service.CreateTaskTypeFieldInput{
		FieldKey:  request.FieldKey,
		Label:     request.Label,
		DataType:  request.DataType,
		Required:  request.Required,
		SortOrder: request.SortOrder,
		Options:   options,
	})
	if err != nil {
		writeServiceError(c, err)
		return
	}
	response.JSON(c, http.StatusCreated, field)
}

type setTaskTypeFieldActiveRequest struct {
	IsActive bool `json:"is_active"`
}

// SetFieldActive — PATCH /task-types/:taskTypeID/fields/:fieldID.
func (h *TaskTypeHandler) SetFieldActive(c *gin.Context) {
	claims, ok := middleware.CurrentClaims(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "unauthorized", "Требуется авторизация")
		return
	}
	taskTypeID, err := uuid.Parse(c.Param("taskTypeID"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_request", "taskTypeID должен быть UUID")
		return
	}
	fieldID, err := uuid.Parse(c.Param("fieldID"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_request", "fieldID должен быть UUID")
		return
	}
	var request setTaskTypeFieldActiveRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_request", "Некорректный JSON запроса")
		return
	}
	if err := h.types.SetFieldActive(
		c.Request.Context(), claims.Role, taskTypeID, fieldID, request.IsActive,
	); err != nil {
		writeServiceError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, gin.H{"is_active": request.IsActive})
}

type createTaskTypeFieldOptionRequest struct {
	Value     string `json:"value"`
	Label     string `json:"label"`
	SortOrder int    `json:"sort_order"`
}

// CreateFieldOption — POST /task-types/:taskTypeID/fields/:fieldID/options.
func (h *TaskTypeHandler) CreateFieldOption(c *gin.Context) {
	claims, ok := middleware.CurrentClaims(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "unauthorized", "Требуется авторизация")
		return
	}
	taskTypeID, err := uuid.Parse(c.Param("taskTypeID"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_request", "taskTypeID должен быть UUID")
		return
	}
	fieldID, err := uuid.Parse(c.Param("fieldID"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_request", "fieldID должен быть UUID")
		return
	}
	var request createTaskTypeFieldOptionRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_request", "Некорректный JSON запроса")
		return
	}
	option, err := h.types.CreateFieldOption(
		c.Request.Context(), claims.Role, taskTypeID, fieldID,
		service.CreateTaskTypeFieldOptionInput{
			Value:     request.Value,
			Label:     request.Label,
			SortOrder: request.SortOrder,
		},
	)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	response.JSON(c, http.StatusCreated, option)
}

type attachTaskTypeServiceRequest struct {
	ServiceID uuid.UUID  `json:"service_id"`
	GroupID   *uuid.UUID `json:"group_id"`
}

// AttachService — POST /task-types/:taskTypeID/services.
func (h *TaskTypeHandler) AttachService(c *gin.Context) {
	claims, ok := middleware.CurrentClaims(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "unauthorized", "Требуется авторизация")
		return
	}
	taskTypeID, err := uuid.Parse(c.Param("taskTypeID"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_request", "taskTypeID должен быть UUID")
		return
	}
	var request attachTaskTypeServiceRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_request", "Некорректный JSON запроса")
		return
	}
	if request.ServiceID == uuid.Nil {
		response.Error(c, http.StatusBadRequest, "invalid_request", "service_id обязателен")
		return
	}
	item, err := h.types.AttachService(
		c.Request.Context(), claims.Role, taskTypeID, request.ServiceID, request.GroupID,
	)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	response.JSON(c, http.StatusCreated, item)
}

// DetachService — DELETE /task-types/:taskTypeID/services/:taskTypeServiceID.
func (h *TaskTypeHandler) DetachService(c *gin.Context) {
	claims, ok := middleware.CurrentClaims(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "unauthorized", "Требуется авторизация")
		return
	}
	taskTypeID, err := uuid.Parse(c.Param("taskTypeID"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_request", "taskTypeID должен быть UUID")
		return
	}
	taskTypeServiceID, err := uuid.Parse(c.Param("taskTypeServiceID"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_request", "taskTypeServiceID должен быть UUID")
		return
	}
	if err := h.types.DetachService(
		c.Request.Context(), claims.Role, taskTypeID, taskTypeServiceID,
	); err != nil {
		writeServiceError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

type attachTaskTypeProductRequest struct {
	ProductID uuid.UUID `json:"product_id"`
}

// AttachProduct — POST /task-types/:taskTypeID/products.
func (h *TaskTypeHandler) AttachProduct(c *gin.Context) {
	claims, ok := middleware.CurrentClaims(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "unauthorized", "Требуется авторизация")
		return
	}
	taskTypeID, err := uuid.Parse(c.Param("taskTypeID"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_request", "taskTypeID должен быть UUID")
		return
	}
	var request attachTaskTypeProductRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_request", "Некорректный JSON запроса")
		return
	}
	if request.ProductID == uuid.Nil {
		response.Error(c, http.StatusBadRequest, "invalid_request", "product_id обязателен")
		return
	}
	item, err := h.types.AttachProduct(
		c.Request.Context(), claims.Role, taskTypeID, request.ProductID,
	)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	response.JSON(c, http.StatusCreated, item)
}

// DetachProduct — DELETE /task-types/:taskTypeID/products/:taskTypeProductID.
func (h *TaskTypeHandler) DetachProduct(c *gin.Context) {
	claims, ok := middleware.CurrentClaims(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "unauthorized", "Требуется авторизация")
		return
	}
	taskTypeID, err := uuid.Parse(c.Param("taskTypeID"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_request", "taskTypeID должен быть UUID")
		return
	}
	taskTypeProductID, err := uuid.Parse(c.Param("taskTypeProductID"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_request", "taskTypeProductID должен быть UUID")
		return
	}
	if err := h.types.DetachProduct(
		c.Request.Context(), claims.Role, taskTypeID, taskTypeProductID,
	); err != nil {
		writeServiceError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

type attachTaskTypeEquipmentRequest struct {
	EquipmentTypeID uint64 `json:"equipment_type_id"`
	MinQuantity     int    `json:"min_quantity"`
	MaxQuantity     int    `json:"max_quantity"`
}

// AttachEquipment — POST /task-types/:taskTypeID/equipment.
func (h *TaskTypeHandler) AttachEquipment(c *gin.Context) {
	claims, ok := middleware.CurrentClaims(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "unauthorized", "Требуется авторизация")
		return
	}
	taskTypeID, err := uuid.Parse(c.Param("taskTypeID"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_request", "taskTypeID должен быть UUID")
		return
	}
	var request attachTaskTypeEquipmentRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_request", "Некорректный JSON запроса")
		return
	}
	item, err := h.types.AttachEquipment(
		c.Request.Context(),
		claims.Role,
		taskTypeID,
		service.AttachEquipmentInput{
			EquipmentTypeID: request.EquipmentTypeID,
			MinQuantity:     request.MinQuantity,
			MaxQuantity:     request.MaxQuantity,
		},
	)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	response.JSON(c, http.StatusCreated, item)
}

// DetachEquipment — DELETE /task-types/:taskTypeID/equipment/:equipmentID.
func (h *TaskTypeHandler) DetachEquipment(c *gin.Context) {
	claims, ok := middleware.CurrentClaims(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "unauthorized", "Требуется авторизация")
		return
	}
	taskTypeID, err := uuid.Parse(c.Param("taskTypeID"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_request", "taskTypeID должен быть UUID")
		return
	}
	equipmentID, err := uuid.Parse(c.Param("equipmentID"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_request", "equipmentID должен быть UUID")
		return
	}
	if err := h.types.DetachEquipment(
		c.Request.Context(), claims.Role, taskTypeID, equipmentID,
	); err != nil {
		writeServiceError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
