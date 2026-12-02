package handlers

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"officecom/backend/internal/domain"
	"officecom/backend/internal/httpapi/response"
	"officecom/backend/internal/repository"
)

type actionResponse struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	Barcode   string    `json:"barcode"`
	Price     float64   `json:"price"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func newActionResponse(action domain.Action) actionResponse {
	return actionResponse{
		ID:        action.ID,
		Name:      action.Name,
		Barcode:   action.Barcode,
		Price:     action.Price,
		CreatedAt: action.CreatedAt,
		UpdatedAt: action.UpdatedAt,
	}
}

// ActionService — операции со справочником действий.
type ActionService interface {
	ListActions(
		ctx context.Context,
		filter repository.ActionFilter,
	) ([]domain.Action, int64, error)
	GetAction(ctx context.Context, id uuid.UUID) (*domain.Action, error)
}

// ActionHandler — HTTP-обработчики действий.
type ActionHandler struct {
	service ActionService
}

// NewActionHandler создаёт обработчик действий.
func NewActionHandler(actionService ActionService) *ActionHandler {
	return &ActionHandler{service: actionService}
}

// List возвращает действия.
func (h *ActionHandler) List(c *gin.Context) {
	page, pageNumber, limit, ok := parseListPagination(c)
	if !ok {
		return
	}

	actions, total, err := h.service.ListActions(c.Request.Context(), repository.ActionFilter{
		Search: strings.TrimSpace(c.Query("search")),
		Page:   page,
	})
	if err != nil {
		writeServiceError(c, err)
		return
	}

	responseItems := make([]actionResponse, 0, len(actions))
	for _, action := range actions {
		responseItems = append(responseItems, newActionResponse(action))
	}

	response.JSON(c, http.StatusOK, gin.H{
		"items": responseItems,
		"total": total,
		"page":  pageNumber,
		"limit": limit,
	})
}

// Get возвращает действие по ID.
func (h *ActionHandler) Get(c *gin.Context) {
	actionID, ok := parseUUIDParam(c, "actionID")
	if !ok {
		return
	}

	action, err := h.service.GetAction(c.Request.Context(), actionID)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, newActionResponse(*action))
}
