package handlers_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"officecom/backend/internal/auth"
	"officecom/backend/internal/domain"
	"officecom/backend/internal/httpapi/handlers"
	"officecom/backend/internal/httpapi/middleware"
	"officecom/backend/internal/service"
)

type fakeClaimService struct {
	order *domain.Order
	err   error
}

func (f *fakeClaimService) ClaimForProcessing(
	_ context.Context,
	_ uuid.UUID,
	_ domain.Role,
	_ uuid.UUID,
) (*domain.Order, error) {
	if f.err != nil {
		return nil, f.err
	}
	return f.order, nil
}

func TestClaimOrderHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)

	manager := domain.User{
		ID:       uuid.New(),
		Role:     domain.RoleManager,
		LastName: "Менеджер", FirstName: "Менеджер",
		Email:    "manager@example.com",
		IsActive: true,
	}
	tokens := auth.NewManager("test-secret-at-least-32-characters", time.Hour)
	token, err := tokens.IssueAccess(&manager)
	if err != nil {
		t.Fatalf("issue token: %v", err)
	}

	orderID := uuid.New()
	order := &domain.Order{
		ID:        orderID,
		Status:    domain.OrderStatusNew,
		ManagerID: &manager.ID,
	}

	handler := handlers.NewOrderHandler(&fakeClaimService{order: order})
	router := gin.New()
	router.POST("/orders/:orderID/claim", middleware.Auth(tokens), handler.ClaimOrder)

	req := httptest.NewRequest(http.MethodPost, "/orders/"+orderID.String()+"/claim", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d: %s", rec.Code, http.StatusOK, rec.Body.String())
	}

	var body struct {
		ID        string `json:"id"`
		ManagerID string `json:"manager_id"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if body.ID != orderID.String() {
		t.Fatalf("id = %q, want %q", body.ID, orderID)
	}
	if body.ManagerID != manager.ID.String() {
		t.Fatalf("manager_id = %q, want %q", body.ManagerID, manager.ID)
	}
}

func TestClaimOrderHandlerConflict(t *testing.T) {
	gin.SetMode(gin.TestMode)

	manager := domain.User{ID: uuid.New(), Role: domain.RoleManager, LastName: "Менеджер", FirstName: "Менеджер", IsActive: true}
	tokens := auth.NewManager("test-secret-at-least-32-characters", time.Hour)
	token, err := tokens.IssueAccess(&manager)
	if err != nil {
		t.Fatalf("issue token: %v", err)
	}

	handler := handlers.NewOrderHandler(&fakeClaimService{err: service.ErrConflict})
	router := gin.New()
	router.POST("/orders/:orderID/claim", middleware.Auth(tokens), handler.ClaimOrder)

	req := httptest.NewRequest(http.MethodPost, "/orders/"+uuid.NewString()+"/claim", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusConflict {
		t.Fatalf("status = %d, want %d: %s", rec.Code, http.StatusConflict, rec.Body.String())
	}
}
