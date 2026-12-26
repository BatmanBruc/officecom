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
		Email: "test@example.com",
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

func TestEngineerCanManageEquipment(t *testing.T) {
	tests := []struct {
		method string
		path   string
	}{
		{http.MethodPatch, "/api/v1/equipment/1"},
		{http.MethodPost, "/api/v1/client-equipment"},
		{http.MethodPatch, "/api/v1/client-equipment/1"},
		{http.MethodDelete, "/api/v1/client-equipment/1"},
	}
	for _, tt := range tests {
		rec := performRequest(t, tt.method, tt.path, tokenFor(t, domain.RoleEngineer))
		if rec.Code != http.StatusNotImplemented {
			t.Fatalf("%s %s: status = %d, want %d", tt.method, tt.path, rec.Code, http.StatusNotImplemented)
		}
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

func TestOrderTakeEndpointRemoved(t *testing.T) {
	rec := performRequest(
		t,
		http.MethodPost,
		"/api/v1/orders/123/take",
		tokenFor(t, domain.RoleEngineer),
	)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotFound)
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

func TestRemovedOrderActionsReturnNotFound(t *testing.T) {
	for _, path := range []string{
		"/api/v1/orders/123/complete",
		"/api/v1/orders/123/cancel",
	} {
		rec := performRequest(t, http.MethodPost, path, tokenFor(t, domain.RoleManager))
		if rec.Code != http.StatusNotFound {
			t.Fatalf("%s status = %d, want %d", path, rec.Code, http.StatusNotFound)
		}
	}
}

func TestEngineerCannotMutateOrder(t *testing.T) {
	tests := []struct {
		name   string
		method string
		path   string
	}{
		{"update order", http.MethodPatch, "/api/v1/orders/123"},
		{"create task", http.MethodPost, "/api/v1/orders/123/tasks"},
		{"claim order", http.MethodPost, "/api/v1/orders/123/claim"},
		{"set status", http.MethodPost, "/api/v1/orders/123/status"},
		{"assign order", http.MethodPost, "/api/v1/orders/123/assign"},
		{"complete item", http.MethodPost, "/api/v1/orders/123/items/456/complete"},
		{"update item price", http.MethodPatch, "/api/v1/orders/123/items/456/price"},
		{"add product", http.MethodPost, "/api/v1/orders/123/products"},
		{"remove product", http.MethodDelete, "/api/v1/orders/123/products/456"},
		{"confirm payment", http.MethodPost, "/api/v1/orders/123/confirm-payment"},
		{"create return", http.MethodPost, "/api/v1/orders/123/returns"},
		{"delete order", http.MethodDelete, "/api/v1/orders/123"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := performRequest(t, tt.method, tt.path, tokenFor(t, domain.RoleEngineer))
			if rec.Code != http.StatusForbidden {
				t.Fatalf("status = %d, want %d", rec.Code, http.StatusForbidden)
			}
		})
	}
}

func TestEngineerCanViewOrderAndClaimTask(t *testing.T) {
	orderRec := performRequest(
		t,
		http.MethodGet,
		"/api/v1/orders/123",
		tokenFor(t, domain.RoleEngineer),
	)
	if orderRec.Code != http.StatusNotImplemented {
		t.Fatalf("order status = %d, want %d", orderRec.Code, http.StatusNotImplemented)
	}

	claimRec := performRequest(
		t,
		http.MethodPost,
		"/api/v1/tasks/123/claim",
		tokenFor(t, domain.RoleEngineer),
	)
	if claimRec.Code != http.StatusNotImplemented {
		t.Fatalf("claim status = %d, want %d", claimRec.Code, http.StatusNotImplemented)
	}

	managerClaimRec := performRequest(
		t,
		http.MethodPost,
		"/api/v1/tasks/123/claim",
		tokenFor(t, domain.RoleManager),
	)
	if managerClaimRec.Code != http.StatusForbidden {
		t.Fatalf("manager claim status = %d, want %d", managerClaimRec.Code, http.StatusForbidden)
	}
}

func TestOrderDeletionIsAdminOnly(t *testing.T) {
	managerRec := performRequest(
		t,
		http.MethodDelete,
		"/api/v1/orders/123",
		tokenFor(t, domain.RoleManager),
	)
	if managerRec.Code != http.StatusForbidden {
		t.Fatalf("manager status = %d, want %d", managerRec.Code, http.StatusForbidden)
	}

	adminRec := performRequest(
		t,
		http.MethodDelete,
		"/api/v1/orders/123",
		tokenFor(t, domain.RoleAdmin),
	)
	if adminRec.Code != http.StatusNotImplemented {
		t.Fatalf("admin status = %d, want %d", adminRec.Code, http.StatusNotImplemented)
	}
}

func TestTaskDeletionIsManagerOrAdminOnly(t *testing.T) {
	for _, role := range []domain.Role{domain.RoleEngineer, domain.RoleClient} {
		rec := performRequest(t, http.MethodDelete, "/api/v1/tasks/123", tokenFor(t, role))
		if rec.Code != http.StatusForbidden {
			t.Fatalf("role %s status = %d, want %d", role, rec.Code, http.StatusForbidden)
		}
	}
	for _, role := range []domain.Role{domain.RoleManager, domain.RoleAdmin} {
		rec := performRequest(t, http.MethodDelete, "/api/v1/tasks/123", tokenFor(t, role))
		if rec.Code != http.StatusNotImplemented {
			t.Fatalf("role %s status = %d, want %d", role, rec.Code, http.StatusNotImplemented)
		}
	}
}

func TestOnlinePaymentRouteRemoved(t *testing.T) {
	rec := performRequest(
		t,
		http.MethodPost,
		"/api/v1/orders/123/payment",
		tokenFor(t, domain.RoleClient),
	)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}
}

func TestTaskScanRoutePermissions(t *testing.T) {
	for _, role := range []domain.Role{
		domain.RoleEngineer,
		domain.RoleManager,
		domain.RoleAdmin,
	} {
		rec := performRequest(
			t,
			http.MethodPost,
			"/api/v1/tasks/123/scan",
			tokenFor(t, role),
		)
		if rec.Code != http.StatusNotImplemented {
			t.Fatalf("role %s status = %d, want %d", role, rec.Code, http.StatusNotImplemented)
		}
	}

	rec := performRequest(
		t,
		http.MethodPost,
		"/api/v1/tasks/123/scan",
		tokenFor(t, domain.RoleClient),
	)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("client status = %d, want %d", rec.Code, http.StatusForbidden)
	}
}

func TestManagerCanSetOrderStatus(t *testing.T) {
	rec := performRequest(
		t,
		http.MethodPost,
		"/api/v1/orders/123/status",
		tokenFor(t, domain.RoleManager),
	)

	if rec.Code != http.StatusNotImplemented {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotImplemented)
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
