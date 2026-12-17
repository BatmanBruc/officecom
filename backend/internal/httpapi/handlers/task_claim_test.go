package handlers_test

import (
	"context"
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

type fakeTaskClaimService struct {
	handlers.TaskManagementService
	actorID, taskID uuid.UUID
	err             error
}

func (f *fakeTaskClaimService) Claim(_ context.Context, actorID uuid.UUID, _ domain.Role, taskID uuid.UUID) (*domain.Task, error) {
	f.actorID, f.taskID = actorID, taskID
	if f.err != nil {
		return nil, f.err
	}
	return &domain.Task{ID: taskID, EngineerID: &actorID, Status: domain.TaskStatusInProgress}, nil
}
func TestTaskClaimHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, tc := range []struct {
		name string
		err  error
		want int
	}{
		{"success", nil, http.StatusOK}, {"conflict", service.ErrConflict, http.StatusConflict}, {"missing", service.ErrNotFound, http.StatusNotFound},
	} {
		t.Run(tc.name, func(t *testing.T) {
			engineer := domain.User{ID: uuid.New(), Role: domain.RoleEngineer, IsActive: true}
			tokens := auth.NewManager("test-secret-at-least-32-characters", time.Hour)
			token, err := tokens.IssueAccess(&engineer)
			if err != nil {
				t.Fatal(err)
			}
			svc := &fakeTaskClaimService{err: tc.err}
			router := gin.New()
			router.POST("/tasks/:taskID/claim", middleware.Auth(tokens), handlers.NewTaskHandler(svc).Claim)
			taskID := uuid.New()
			req := httptest.NewRequest(http.MethodPost, "/tasks/"+taskID.String()+"/claim", nil)
			req.Header.Set("Authorization", "Bearer "+token)
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)
			if rec.Code != tc.want {
				t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
			}
			if svc.actorID != engineer.ID || svc.taskID != taskID {
				t.Fatal("claim must use authenticated identity and route task")
			}
		})
	}
}
