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
)

// TaskTypeManagementService — операции с шаблонами задач.
type TaskTypeManagementService interface {
	List(ctx context.Context, role domain.Role, includeInactive bool) ([]domain.TaskType, error)
	Get(ctx context.Context, role domain.Role, id uuid.UUID) (*domain.TaskType, error)
	Create(ctx context.Context, role domain.Role, input domain.TaskType) (*domain.TaskType, error)
	Update(ctx context.Context, role domain.Role, id uuid.UUID, input domain.TaskType) (*domain.TaskType, error)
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

// ProductTypeHandler — список групп товаров.
type ProductTypeHandler struct {
	types ProductTypeService
}

// ProductTypeService — чтение групп товаров.
type ProductTypeService interface {
	List(ctx context.Context) ([]domain.ProductType, error)
}

// NewProductTypeHandler создаёт обработчик.
func NewProductTypeHandler(types ProductTypeService) *ProductTypeHandler {
	return &ProductTypeHandler{types: types}
}

func (h *ProductTypeHandler) List(c *gin.Context) {
	items, err := h.types.List(c.Request.Context())
	if err != nil {
		writeServiceError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, gin.H{"items": items})
}
