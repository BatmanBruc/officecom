package handlers

import (
	"context"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"officecom/backend/internal/domain"
	"officecom/backend/internal/httpapi/middleware"
	"officecom/backend/internal/httpapi/response"
	"officecom/backend/internal/repository"
	"officecom/backend/internal/service"
)

// TaskManagementService — операции с задачами.
type TaskManagementService interface {
	Claim(ctx context.Context, actorID uuid.UUID, role domain.Role, taskID uuid.UUID) (*domain.Task, error)
	Create(ctx context.Context, input service.CreateTaskInput) (*domain.Task, error)
	CreateStandaloneTask(ctx context.Context, input service.CreateStandaloneTaskInput) (*domain.Task, error)
	List(ctx context.Context, actorID uuid.UUID, role domain.Role, filter repository.TaskFilter) ([]domain.Task, int64, error)
	Get(ctx context.Context, actorID uuid.UUID, role domain.Role, taskID uuid.UUID) (*domain.Task, error)
	Update(ctx context.Context, input service.UpdateTaskInput) (*domain.Task, error)
	UpdateComposition(ctx context.Context, input service.UpdateTaskCompositionInput) (*domain.Task, error)
	UpdateTaskServiceQuantity(ctx context.Context, input service.UpdateTaskServiceQuantityInput) (*domain.Task, error)
	AddProduct(ctx context.Context, input service.AddTaskProductInput) (*domain.Task, error)
	RemoveService(ctx context.Context, input service.RemoveTaskServiceInput) (*domain.Task, error)
	UpdateProductQuantity(ctx context.Context, input service.UpdateTaskProductQuantityInput) (*domain.Task, error)
	RemoveProduct(ctx context.Context, input service.RemoveTaskProductInput) (*domain.Task, error)
	ChangeService(ctx context.Context, input service.ChangeTaskServiceInput) (*domain.Task, error)
	Scan(ctx context.Context, input service.ScanTaskInput) (*service.TaskScanResult, error)
	History(ctx context.Context, actorID uuid.UUID, role domain.Role, taskID uuid.UUID) ([]domain.TaskServiceHistory, error)
	StatusHistory(ctx context.Context, actorID uuid.UUID, role domain.Role, taskID uuid.UUID) ([]domain.TaskStatusHistory, error)
	Events(ctx context.Context, actorID uuid.UUID, role domain.Role, taskID uuid.UUID) ([]service.TaskHistoryItem, error)
	Delete(ctx context.Context, actorID uuid.UUID, role domain.Role, taskID uuid.UUID) error
}

// TaskHandler — HTTP-обработчики задач.
type TaskHandler struct {
	tasks TaskManagementService
}

// NewTaskHandler создаёт обработчик задач.
func NewTaskHandler(tasks TaskManagementService) *TaskHandler {
	return &TaskHandler{tasks: tasks}
}

type taskServiceSelectionRequest struct {
	TaskTypeServiceID *uuid.UUID        `json:"task_type_service_id"`
	ServiceID         uuid.UUID         `json:"service_id"`
	Quantity          int               `json:"quantity"`
	Options           map[string]string `json:"options"`
}

type taskProductSelectionRequest struct {
	TaskTypeProductID uuid.UUID `json:"task_type_product_id"`
	ProductID         uuid.UUID `json:"product_id"`
	Quantity          int       `json:"quantity"`
}

type createTaskRequest struct {
	TaskTypeID        uuid.UUID                     `json:"task_type_id"`
	EngineerID        *uuid.UUID                    `json:"engineer_id"`
	EquipmentIDs      []uint64                      `json:"equipment_ids"`
	ServiceSelections []taskServiceSelectionRequest `json:"service_selections"`
	ProductSelections []taskProductSelectionRequest `json:"product_selections"`
	Comment           string                        `json:"comment"`
	DueDate           *time.Time                    `json:"due_date"`
	Attributes        map[string]any                `json:"attributes"`
}

type createStandaloneTaskRequest struct {
	TaskTypeID        uuid.UUID                     `json:"task_type_id"`
	EngineerID        *uuid.UUID                    `json:"engineer_id"`
	EquipmentIDs      []uint64                      `json:"equipment_ids"`
	ServiceSelections []taskServiceSelectionRequest `json:"service_selections"`
	ProductSelections []taskProductSelectionRequest `json:"product_selections"`
	Comment           string                        `json:"comment"`
	DueDate           *time.Time                    `json:"due_date"`
	Attributes        map[string]any                `json:"attributes"`
}

// Create — POST /orders/:orderID/tasks.
func (h *TaskHandler) Create(c *gin.Context) {
	claims, ok := middleware.CurrentClaims(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "unauthorized", "Требуется авторизация")
		return
	}
	orderID, ok := parseUUIDParam(c, "orderID")
	if !ok {
		return
	}
	var request createTaskRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_request", "Некорректный JSON запроса")
		return
	}
	services := make([]service.TaskServiceSelection, 0, len(request.ServiceSelections))
	for _, item := range request.ServiceSelections {
		services = append(services, service.TaskServiceSelection{
			TaskTypeServiceID: item.TaskTypeServiceID,
			ServiceID:         item.ServiceID,
			Quantity:          item.Quantity,
			Options:           item.Options,
		})
	}
	products := make([]service.TaskProductSelection, 0, len(request.ProductSelections))
	for _, item := range request.ProductSelections {
		products = append(products, service.TaskProductSelection{
			TaskTypeProductID: item.TaskTypeProductID,
			ProductID:         item.ProductID,
			Quantity:          item.Quantity,
		})
	}
	task, err := h.tasks.Create(c.Request.Context(), service.CreateTaskInput{
		ActorID:           claims.UserID,
		ActorRole:         claims.Role,
		OrderID:           orderID,
		TaskTypeID:        request.TaskTypeID,
		EngineerID:        request.EngineerID,
		EquipmentIDs:      request.EquipmentIDs,
		ServiceSelections: services,
		ProductSelections: products,
		Comment:           request.Comment,
		DueDate:           request.DueDate,
		Attributes:        request.Attributes,
	})
	if err != nil {
		writeServiceError(c, err)
		return
	}
	response.JSON(c, http.StatusCreated, taskForRole(task, claims.Role))
}

// CreateStandalone — POST /tasks.
func (h *TaskHandler) CreateStandalone(c *gin.Context) {
	claims, ok := middleware.CurrentClaims(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "unauthorized", "Требуется авторизация")
		return
	}
	var request createStandaloneTaskRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_request", "Некорректный JSON запроса")
		return
	}
	services := make([]service.TaskServiceSelection, 0, len(request.ServiceSelections))
	for _, item := range request.ServiceSelections {
		services = append(services, service.TaskServiceSelection{
			TaskTypeServiceID: item.TaskTypeServiceID,
			ServiceID:         item.ServiceID,
			Quantity:          item.Quantity,
			Options:           item.Options,
		})
	}
	products := make([]service.TaskProductSelection, 0, len(request.ProductSelections))
	for _, item := range request.ProductSelections {
		products = append(products, service.TaskProductSelection{
			TaskTypeProductID: item.TaskTypeProductID,
			ProductID:         item.ProductID,
			Quantity:          item.Quantity,
		})
	}
	task, err := h.tasks.CreateStandaloneTask(c.Request.Context(), service.CreateStandaloneTaskInput{
		ActorID:           claims.UserID,
		ActorRole:         claims.Role,
		TaskTypeID:        request.TaskTypeID,
		EngineerID:        request.EngineerID,
		EquipmentIDs:      request.EquipmentIDs,
		ServiceSelections: services,
		ProductSelections: products,
		Comment:           request.Comment,
		DueDate:           request.DueDate,
		Attributes:        request.Attributes,
	})
	if err != nil {
		writeServiceError(c, err)
		return
	}
	response.JSON(c, http.StatusCreated, taskForRole(task, claims.Role))
}

// List — GET /tasks.
func (h *TaskHandler) List(c *gin.Context) {
	claims, ok := middleware.CurrentClaims(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "unauthorized", "Требуется авторизация")
		return
	}
	page, pageNumber, limit, ok := parseListPagination(c)
	if !ok {
		return
	}
	filter := repository.TaskFilter{
		Search:       strings.TrimSpace(c.Query("search")),
		TaskTypeCode: strings.TrimSpace(c.Query("task_type_code")),
		HasEquipment: c.Query("has_equipment") == "true",
		Page:         page,
	}
	if raw := c.Query("order_id"); raw != "" {
		orderID, err := uuid.Parse(raw)
		if err != nil {
			response.Error(c, http.StatusBadRequest, "invalid_request", "order_id должен быть UUID")
			return
		}
		filter.OrderID = &orderID
	}
	if raw := c.Query("engineer_id"); raw != "" {
		engineerID, err := uuid.Parse(raw)
		if err != nil {
			response.Error(c, http.StatusBadRequest, "invalid_request", "engineer_id должен быть UUID")
			return
		}
		filter.EngineerID = &engineerID
	}
	if raw := strings.TrimSpace(c.Query("equipment_id")); raw != "" {
		equipmentID, err := strconv.ParseUint(raw, 10, 64)
		if err != nil {
			response.Error(c, http.StatusBadRequest, "invalid_request", "equipment_id должен быть числом")
			return
		}
		filter.EquipmentID = &equipmentID
	}
	if raw := strings.TrimSpace(c.Query("status")); raw != "" {
		status := domain.TaskStatus(raw)
		if !status.Valid() {
			response.Error(c, http.StatusBadRequest, "invalid_request", "Некорректный статус задачи")
			return
		}
		filter.Status = &status
	}

	items, total, err := h.tasks.List(c.Request.Context(), claims.UserID, claims.Role, filter)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	for index := range items {
		items[index] = *taskForRole(&items[index], claims.Role)
	}
	response.JSON(c, http.StatusOK, gin.H{
		"items": items, "total": total, "page": pageNumber, "limit": limit,
	})
}

// Get — GET /tasks/:taskID.
func (h *TaskHandler) Get(c *gin.Context) {
	claims, ok := middleware.CurrentClaims(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "unauthorized", "Требуется авторизация")
		return
	}
	taskID, ok := taskIDParam(c)
	if !ok {
		return
	}
	task, err := h.tasks.Get(c.Request.Context(), claims.UserID, claims.Role, taskID)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, taskForRole(task, claims.Role))
}

// Claim — POST /tasks/:taskID/claim. The authenticated engineer is the assignee.
func (h *TaskHandler) Claim(c *gin.Context) {
	claims, ok := middleware.CurrentClaims(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "unauthorized", "Требуется авторизация")
		return
	}
	taskID, ok := taskIDParam(c)
	if !ok {
		return
	}
	task, err := h.tasks.Claim(c.Request.Context(), claims.UserID, claims.Role, taskID)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, taskForRole(task, claims.Role))
}

type updateTaskRequest struct {
	EngineerID     *uuid.UUID         `json:"engineer_id"`
	ClearEngineer  bool               `json:"clear_engineer"`
	Status         *domain.TaskStatus `json:"status"`
	WorkDone       *string            `json:"work_done"`
	PostponeReason *string            `json:"postpone_reason"`
	// WaitingReason — устаревшее имя postpone_reason, оставлено для совместимости.
	WaitingReason *string         `json:"waiting_reason"`
	ReturnReason  *string         `json:"return_reason"`
	RefundAmount  *float64        `json:"refund_amount"`
	RefundFinal   *bool           `json:"refund_final"`
	Comment       *string         `json:"comment"`
	DueDate       *time.Time      `json:"due_date"`
	Attributes    *map[string]any `json:"attributes"`
}

// Update — PATCH /tasks/:taskID.
func (h *TaskHandler) Update(c *gin.Context) {
	claims, ok := middleware.CurrentClaims(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "unauthorized", "Требуется авторизация")
		return
	}
	taskID, ok := taskIDParam(c)
	if !ok {
		return
	}
	var request updateTaskRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_request", "Некорректный JSON запроса")
		return
	}
	postponeReason := request.PostponeReason
	if postponeReason == nil {
		postponeReason = request.WaitingReason
	}
	task, err := h.tasks.Update(c.Request.Context(), service.UpdateTaskInput{
		ActorID:        claims.UserID,
		ActorRole:      claims.Role,
		TaskID:         taskID,
		EngineerID:     request.EngineerID,
		ClearEngineer:  request.ClearEngineer,
		Status:         request.Status,
		WorkDone:       request.WorkDone,
		PostponeReason: postponeReason,
		ReturnReason:   request.ReturnReason,
		RefundAmount:   request.RefundAmount,
		RefundFinal:    request.RefundFinal,
		Comment:        request.Comment,
		DueDate:        request.DueDate,
		Attributes:     request.Attributes,
	})
	if err != nil {
		writeServiceError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, taskForRole(task, claims.Role))
}

type changeTaskServiceRequest struct {
	TaskTypeServiceID uuid.UUID `json:"task_type_service_id"`
	ServiceID         uuid.UUID `json:"service_id"`
	Reason            string    `json:"reason"`
}

type scanTaskRequest struct {
	Barcode string `json:"barcode"`
}

type addTaskProductRequest struct {
	ProductID uuid.UUID `json:"product_id"`
	Quantity  int       `json:"quantity"`
}

// AddProduct — POST /tasks/:taskID/products.
func (h *TaskHandler) AddProduct(c *gin.Context) {
	claims, ok := middleware.CurrentClaims(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "unauthorized", "Требуется авторизация")
		return
	}
	taskID, ok := taskIDParam(c)
	if !ok {
		return
	}
	var request addTaskProductRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_request", "Некорректный JSON")
		return
	}
	task, err := h.tasks.AddProduct(c.Request.Context(), service.AddTaskProductInput{
		ActorID:   claims.UserID,
		ActorRole: claims.Role,
		TaskID:    taskID,
		ProductID: request.ProductID,
		Quantity:  request.Quantity,
	})
	if err != nil {
		writeServiceError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, taskForRole(task, claims.Role))
}

// RemoveService — DELETE /tasks/:taskID/services/:serviceID.
func (h *TaskHandler) RemoveService(c *gin.Context) {
	claims, ok := middleware.CurrentClaims(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "unauthorized", "Требуется авторизация")
		return
	}
	taskID, ok := taskIDParam(c)
	if !ok {
		return
	}
	serviceID, err := strconv.ParseUint(c.Param("serviceID"), 10, 64)
	if err != nil || serviceID == 0 {
		response.Error(c, http.StatusBadRequest, "invalid_request", "Некорректная услуга")
		return
	}
	task, err := h.tasks.RemoveService(c.Request.Context(), service.RemoveTaskServiceInput{
		ActorID:       claims.UserID,
		ActorRole:     claims.Role,
		TaskID:        taskID,
		TaskServiceID: serviceID,
	})
	if err != nil {
		writeServiceError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, taskForRole(task, claims.Role))
}

type updateTaskProductQuantityRequest struct {
	Quantity int `json:"quantity"`
}

// UpdateProductQuantity — PATCH /tasks/:taskID/products/:productItemID/quantity.
func (h *TaskHandler) UpdateProductQuantity(c *gin.Context) {
	claims, ok := middleware.CurrentClaims(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "unauthorized", "Требуется авторизация")
		return
	}
	taskID, ok := taskIDParam(c)
	if !ok {
		return
	}
	productItemID, err := strconv.ParseUint(c.Param("productItemID"), 10, 64)
	if err != nil || productItemID == 0 {
		response.Error(c, http.StatusBadRequest, "invalid_request", "Некорректный товар")
		return
	}
	var request updateTaskProductQuantityRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_request", "Некорректный JSON")
		return
	}
	task, err := h.tasks.UpdateProductQuantity(
		c.Request.Context(),
		service.UpdateTaskProductQuantityInput{
			ActorID:       claims.UserID,
			ActorRole:     claims.Role,
			TaskID:        taskID,
			TaskProductID: productItemID,
			Quantity:      request.Quantity,
		},
	)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, taskForRole(task, claims.Role))
}

// RemoveProduct — DELETE /tasks/:taskID/products/:productItemID.
func (h *TaskHandler) RemoveProduct(c *gin.Context) {
	claims, ok := middleware.CurrentClaims(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "unauthorized", "Требуется авторизация")
		return
	}
	taskID, ok := taskIDParam(c)
	if !ok {
		return
	}
	productItemID, err := strconv.ParseUint(c.Param("productItemID"), 10, 64)
	if err != nil || productItemID == 0 {
		response.Error(c, http.StatusBadRequest, "invalid_request", "Некорректный товар")
		return
	}
	task, err := h.tasks.RemoveProduct(c.Request.Context(), service.RemoveTaskProductInput{
		ActorID:       claims.UserID,
		ActorRole:     claims.Role,
		TaskID:        taskID,
		TaskProductID: productItemID,
	})
	if err != nil {
		writeServiceError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, taskForRole(task, claims.Role))
}

// Scan — POST /tasks/:taskID/scan.
func (h *TaskHandler) Scan(c *gin.Context) {
	claims, ok := middleware.CurrentClaims(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "unauthorized", "Требуется авторизация")
		return
	}
	taskID, ok := taskIDParam(c)
	if !ok {
		return
	}
	var request scanTaskRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_request", "Некорректный JSON запроса")
		return
	}
	result, err := h.tasks.Scan(c.Request.Context(), service.ScanTaskInput{
		ActorID:   claims.UserID,
		ActorRole: claims.Role,
		TaskID:    taskID,
		Barcode:   request.Barcode,
	})
	if err != nil {
		writeServiceError(c, err)
		return
	}
	if result != nil && result.Task != nil {
		result.Task = taskForRole(result.Task, claims.Role)
	}
	response.JSON(c, http.StatusOK, result)
}

type updateTaskCompositionRequest struct {
	Services *[]taskServiceSelectionRequest `json:"services"`
	Products *[]taskProductSelectionRequest `json:"products"`
	Reason   string                         `json:"reason"`
}

type updateTaskServiceQuantityRequest struct {
	Quantity int    `json:"quantity"`
	Reason   string `json:"reason"`
}

// UpdateTaskServiceQuantity — PATCH /tasks/:taskID/services/:serviceID/quantity.
func (h *TaskHandler) UpdateTaskServiceQuantity(c *gin.Context) {
	claims, ok := middleware.CurrentClaims(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "unauthorized", "Требуется авторизация")
		return
	}
	taskID, ok := taskIDParam(c)
	if !ok {
		return
	}
	serviceID, err := strconv.ParseUint(c.Param("serviceID"), 10, 64)
	if err != nil || serviceID == 0 {
		response.Error(c, http.StatusBadRequest, "invalid_request", "Некорректная услуга")
		return
	}
	var request updateTaskServiceQuantityRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_request", "Некорректный JSON")
		return
	}
	task, err := h.tasks.UpdateTaskServiceQuantity(
		c.Request.Context(),
		service.UpdateTaskServiceQuantityInput{
			ActorID:       claims.UserID,
			ActorRole:     claims.Role,
			TaskID:        taskID,
			TaskServiceID: serviceID,
			Quantity:      request.Quantity,
			Reason:        request.Reason,
		},
	)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, taskForRole(task, claims.Role))
}

// UpdateComposition — PATCH /tasks/:taskID/composition.
func (h *TaskHandler) UpdateComposition(c *gin.Context) {
	claims, ok := middleware.CurrentClaims(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "unauthorized", "Требуется авторизация")
		return
	}
	taskID, ok := taskIDParam(c)
	if !ok {
		return
	}
	var request updateTaskCompositionRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_request", "Некорректный JSON запроса")
		return
	}
	var services *[]service.TaskServiceSelection
	if request.Services != nil {
		mapped := make([]service.TaskServiceSelection, 0, len(*request.Services))
		for _, item := range *request.Services {
			mapped = append(mapped, service.TaskServiceSelection{
				TaskTypeServiceID: item.TaskTypeServiceID,
				ServiceID:         item.ServiceID,
				Quantity:          item.Quantity,
				Options:           item.Options,
			})
		}
		services = &mapped
	}
	var products *[]service.TaskProductSelection
	if request.Products != nil {
		mapped := make([]service.TaskProductSelection, 0, len(*request.Products))
		for _, item := range *request.Products {
			mapped = append(mapped, service.TaskProductSelection{
				TaskTypeProductID: item.TaskTypeProductID,
				ProductID:         item.ProductID,
				Quantity:          item.Quantity,
			})
		}
		products = &mapped
	}
	task, err := h.tasks.UpdateComposition(c.Request.Context(), service.UpdateTaskCompositionInput{
		ActorID:   claims.UserID,
		ActorRole: claims.Role,
		TaskID:    taskID,
		Services:  services,
		Products:  products,
		Reason:    request.Reason,
	})
	if err != nil {
		writeServiceError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, taskForRole(task, claims.Role))
}

// ChangeService — PATCH /tasks/:taskID/service.
func (h *TaskHandler) ChangeService(c *gin.Context) {
	claims, ok := middleware.CurrentClaims(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "unauthorized", "Требуется авторизация")
		return
	}
	taskID, ok := taskIDParam(c)
	if !ok {
		return
	}
	var request changeTaskServiceRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_request", "Некорректный JSON запроса")
		return
	}
	task, err := h.tasks.ChangeService(c.Request.Context(), service.ChangeTaskServiceInput{
		ActorID:           claims.UserID,
		ActorRole:         claims.Role,
		TaskID:            taskID,
		TaskTypeServiceID: request.TaskTypeServiceID,
		ServiceID:         request.ServiceID,
		Reason:            request.Reason,
	})
	if err != nil {
		writeServiceError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, taskForRole(task, claims.Role))
}

// History — GET /tasks/:taskID/history.
func (h *TaskHandler) History(c *gin.Context) {
	claims, ok := middleware.CurrentClaims(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "unauthorized", "Требуется авторизация")
		return
	}
	taskID, ok := taskIDParam(c)
	if !ok {
		return
	}
	items, err := h.tasks.History(c.Request.Context(), claims.UserID, claims.Role, taskID)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, gin.H{"items": items})
}

// StatusHistory — GET /tasks/:taskID/status-history.
func (h *TaskHandler) StatusHistory(c *gin.Context) {
	claims, ok := middleware.CurrentClaims(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "unauthorized", "Требуется авторизация")
		return
	}
	taskID, ok := taskIDParam(c)
	if !ok {
		return
	}
	items, err := h.tasks.StatusHistory(c.Request.Context(), claims.UserID, claims.Role, taskID)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, gin.H{"items": items})
}

// Events — GET /tasks/:taskID/events.
func (h *TaskHandler) Events(c *gin.Context) {
	claims, ok := middleware.CurrentClaims(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "unauthorized", "Требуется авторизация")
		return
	}
	taskID, ok := taskIDParam(c)
	if !ok {
		return
	}
	items, err := h.tasks.Events(c.Request.Context(), claims.UserID, claims.Role, taskID)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, gin.H{"items": items})
}

// Delete — DELETE /tasks/:taskID.
func (h *TaskHandler) Delete(c *gin.Context) {
	claims, ok := middleware.CurrentClaims(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "unauthorized", "Требуется авторизация")
		return
	}
	taskID, ok := taskIDParam(c)
	if !ok {
		return
	}
	if err := h.tasks.Delete(c.Request.Context(), claims.UserID, claims.Role, taskID); err != nil {
		writeServiceError(c, err)
		return
	}
	response.JSON(c, http.StatusNoContent, nil)
}

func taskIDParam(c *gin.Context) (uuid.UUID, bool) {
	id, err := uuid.Parse(c.Param("taskID"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_request", "taskID должен быть UUID")
		return uuid.Nil, false
	}
	return id, true
}

// taskForRole скрывает деньги от инженера: задача — только работа.
func taskForRole(task *domain.Task, role domain.Role) *domain.Task {
	if task == nil || role != domain.RoleEngineer {
		return task
	}
	for index := range task.Services {
		task.Services[index].UnitPrice = 0
		task.Services[index].TotalPrice = 0
		task.Services[index].InitialUnitPrice = 0
		task.Services[index].PriceAdjustmentComment = ""
		task.Services[index].PriceAdjustedAt = nil
	}
	for index := range task.Products {
		task.Products[index].UnitPrice = 0
		task.Products[index].TotalPrice = 0
	}
	for index := range task.Returns {
		task.Returns[index].Amount = 0
	}
	return task
}
