package router_test

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"

	"officecom/backend/internal/auth"
	"officecom/backend/internal/config"
	"officecom/backend/internal/domain"
	"officecom/backend/internal/httpapi/router"
)

const (
	testSecret    = "test-secret-for-router-tests-32-chars"
	testAccessTTL = time.Hour
)

func testRouter() http.Handler {
	cfg := &config.Config{
		Env:            "test",
		CORSOrigins:    []string{"http://localhost:5173"},
		JWTSecret:      testSecret,
		AccessTokenTTL: testAccessTTL,
	}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	return router.New(cfg, nil, log, router.Dependencies{})
}

func tokenFor(t *testing.T, role domain.Role) string {
	t.Helper()

	manager := auth.NewManager(testSecret, testAccessTTL)
	token, err := manager.IssueAccess(&domain.User{
		ID:       uuid.New(),
		Role:     role,
		LastName: "Тестовый пользователь", FirstName: "Тестовый пользователь",
		Email:    "test@example.com",
	})
	if err != nil {
		t.Fatalf("issue token: %v", err)
	}
	return token
}

func performRequest(t *testing.T, method, path, token string) *httptest.ResponseRecorder {
	t.Helper()

	req := httptest.NewRequest(method, path, nil)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	rec := httptest.NewRecorder()
	testRouter().ServeHTTP(rec, req)
	return rec
}

func errorCode(t *testing.T, rec *httptest.ResponseRecorder) string {
	t.Helper()

	var body struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	return body.Error.Code
}

func TestHealthz(t *testing.T) {
	rec := performRequest(t, http.MethodGet, "/healthz", "")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if rec.Header().Get("X-Request-ID") == "" {
		t.Fatal("X-Request-ID header must be set")
	}

	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if body["status"] != "ok" {
		t.Fatalf("status field = %v, want ok", body["status"])
	}
}

func TestReadyzWithoutDatabase(t *testing.T) {
	rec := performRequest(t, http.MethodGet, "/readyz", "")

	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusServiceUnavailable)
	}
}

func TestProtectedEndpointRequiresAuth(t *testing.T) {
	rec := performRequest(t, http.MethodGet, "/api/v1/orders", "")

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
	if got := rec.Header().Get("WWW-Authenticate"); got == "" {
		t.Fatal("WWW-Authenticate header must be set")
	}
	if code := errorCode(t, rec); code != "unauthorized" {
		t.Fatalf("error code = %q, want unauthorized", code)
	}
}

func TestInvalidTokenRejected(t *testing.T) {
	rec := performRequest(t, http.MethodGet, "/api/v1/orders", "not-a-jwt")

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
}

func TestAuthorizedEndpointReturnsNotImplemented(t *testing.T) {
	rec := performRequest(t, http.MethodGet, "/api/v1/orders", tokenFor(t, domain.RoleClient))

	if rec.Code != http.StatusNotImplemented {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotImplemented)
	}
	if code := errorCode(t, rec); code != "not_implemented" {
		t.Fatalf("error code = %q, want not_implemented", code)
	}
}

func TestClientForbiddenToManageServices(t *testing.T) {
	rec := performRequest(t, http.MethodPost, "/api/v1/services", tokenFor(t, domain.RoleClient))

	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusForbidden)
	}
	if code := errorCode(t, rec); code != "forbidden" {
		t.Fatalf("error code = %q, want forbidden", code)
	}
}

func TestManagerCanManageServices(t *testing.T) {
	rec := performRequest(t, http.MethodPost, "/api/v1/services", tokenFor(t, domain.RoleManager))

	if rec.Code != http.StatusNotImplemented {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotImplemented)
	}
}

func TestManagerAndAdminCanCreateUsers(t *testing.T) {
	tests := []struct {
		name string
		role domain.Role
		want int
	}{
		{"manager allowed", domain.RoleManager, http.StatusNotImplemented},
		{"admin allowed", domain.RoleAdmin, http.StatusNotImplemented},
		{"client forbidden", domain.RoleClient, http.StatusForbidden},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := performRequest(t, http.MethodPost, "/api/v1/users", tokenFor(t, tt.role))
			if rec.Code != tt.want {
				t.Fatalf("status = %d, want %d", rec.Code, tt.want)
			}
		})
	}
}

func TestManagerCanReadUsers(t *testing.T) {
	rec := performRequest(t, http.MethodGet, "/api/v1/users", tokenFor(t, domain.RoleManager))

	if rec.Code != http.StatusNotImplemented {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotImplemented)
	}
}

func TestAdminInheritsManagerScope(t *testing.T) {
	rec := performRequest(t, http.MethodGet, "/api/v1/users", tokenFor(t, domain.RoleAdmin))

	if rec.Code != http.StatusNotImplemented {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotImplemented)
	}
}

func TestEngineerCanTakeOrder(t *testing.T) {
	rec := performRequest(
		t,
		http.MethodPost,
		"/api/v1/orders/123/take",
		tokenFor(t, domain.RoleEngineer),
	)

	if rec.Code != http.StatusNotImplemented {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotImplemented)
	}
}

func TestClientCannotTakeOrder(t *testing.T) {
	rec := performRequest(
		t,
		http.MethodPost,
		"/api/v1/orders/123/take",
		tokenFor(t, domain.RoleClient),
	)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusForbidden)
	}
}

func TestManagerCanAssignOrder(t *testing.T) {
	rec := performRequest(
		t,
		http.MethodPost,
		"/api/v1/orders/123/assign",
		tokenFor(t, domain.RoleManager),
	)

	if rec.Code != http.StatusNotImplemented {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotImplemented)
	}
}

func TestClientCannotAssignOrder(t *testing.T) {
	rec := performRequest(
		t,
		http.MethodPost,
		"/api/v1/orders/123/assign",
		tokenFor(t, domain.RoleClient),
	)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusForbidden)
	}
}

func TestEngineerCanCompleteOrder(t *testing.T) {
	rec := performRequest(
		t,
		http.MethodPost,
		"/api/v1/orders/123/complete",
		tokenFor(t, domain.RoleEngineer),
	)

	if rec.Code != http.StatusNotImplemented {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotImplemented)
	}
}

func TestClientCanCancelOrder(t *testing.T) {
	rec := performRequest(
		t,
		http.MethodPost,
		"/api/v1/orders/123/cancel",
		tokenFor(t, domain.RoleClient),
	)

	if rec.Code != http.StatusNotImplemented {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotImplemented)
	}
}

func TestGenericStatusEndpointRemoved(t *testing.T) {
	rec := performRequest(
		t,
		http.MethodPost,
		"/api/v1/orders/123/status",
		tokenFor(t, domain.RoleAdmin),
	)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}
}

func TestPublicOrderDoesNotRequireAuth(t *testing.T) {
	rec := performRequest(t, http.MethodGet, "/api/v1/public/orders/token", "")

	if rec.Code != http.StatusNotImplemented {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotImplemented)
	}
}

func TestNotificationsRequireAuth(t *testing.T) {
	rec := performRequest(t, http.MethodGet, "/api/v1/notifications", "")

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
}

func TestNotificationRoutes(t *testing.T) {
	tests := []struct {
		name   string
		method string
		path   string
	}{
		{"list", http.MethodGet, "/api/v1/notifications"},
		{"unread count", http.MethodGet, "/api/v1/notifications/unread-count"},
		{"mark read", http.MethodPatch, "/api/v1/notifications/123/read"},
		{"mark all read", http.MethodPost, "/api/v1/notifications/read-all"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := performRequest(t, tt.method, tt.path, tokenFor(t, domain.RoleClient))

			if rec.Code != http.StatusNotImplemented {
				t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotImplemented)
			}
		})
	}
}

func TestClaimRouteRequiresManager(t *testing.T) {
	rec := performRequest(
		t,
		http.MethodPost,
		"/api/v1/orders/123/claim",
		tokenFor(t, domain.RoleClient),
	)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("client status = %d, want %d", rec.Code, http.StatusForbidden)
	}

	rec = performRequest(
		t,
		http.MethodPost,
		"/api/v1/orders/123/claim",
		tokenFor(t, domain.RoleManager),
	)
	if rec.Code != http.StatusNotImplemented {
		t.Fatalf("manager status = %d, want %d without wired service", rec.Code, http.StatusNotImplemented)
	}
}

func TestResetPasswordRouteRegistered(t *testing.T) {
	rec := performRequest(t, http.MethodPost, "/api/v1/auth/reset-password", "")

	if rec.Code != http.StatusNotImplemented {
		t.Fatalf("status = %d, want %d without wired service", rec.Code, http.StatusNotImplemented)
	}
}

func TestUnknownRoute(t *testing.T) {
	rec := performRequest(t, http.MethodGet, "/api/v1/unknown", "")

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}
}

func TestCORSPreflight(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodOptions, "/api/v1/orders", nil)
	req.Header.Set("Origin", "http://localhost:5173")
	req.Header.Set("Access-Control-Request-Method", http.MethodGet)

	testRouter().ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNoContent)
	}
	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "http://localhost:5173" {
		t.Fatalf("Allow-Origin = %q, want http://localhost:5173", got)
	}
}

func TestMethodNotAllowed(t *testing.T) {
	rec := performRequest(t, http.MethodDelete, "/healthz", "")

	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusMethodNotAllowed)
	}
}
