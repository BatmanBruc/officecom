package domain_test

import (
	"testing"

	"officecom/backend/internal/domain"
)

func TestRoles(t *testing.T) {
	valid := []domain.Role{
		domain.RoleClient,
		domain.RoleEngineer,
		domain.RoleManager,
		domain.RoleAdmin,
	}
	for _, role := range valid {
		if !role.Valid() {
			t.Fatalf("role %q must be valid", role)
		}
	}

	if domain.Role("owner").Valid() {
		t.Fatal("unknown role must be invalid")
	}
}

func TestOrderStatusTransitions(t *testing.T) {
	tests := []struct {
		name string
		from domain.OrderStatus
		to   domain.OrderStatus
		want bool
	}{
		{"new to in_progress", domain.OrderStatusNew, domain.OrderStatusInProgress, true},
		{"new to canceled", domain.OrderStatusNew, domain.OrderStatusCanceled, true},
		{"new to completed", domain.OrderStatusNew, domain.OrderStatusCompleted, false},
		{"in_progress to completed", domain.OrderStatusInProgress, domain.OrderStatusCompleted, true},
		{"in_progress to canceled", domain.OrderStatusInProgress, domain.OrderStatusCanceled, true},
		{"in_progress back to new", domain.OrderStatusInProgress, domain.OrderStatusNew, false},
		{"completed is terminal", domain.OrderStatusCompleted, domain.OrderStatusInProgress, false},
		{"canceled is terminal", domain.OrderStatusCanceled, domain.OrderStatusNew, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.from.CanTransitionTo(tt.to); got != tt.want {
				t.Fatalf("CanTransitionTo(%q -> %q) = %v, want %v", tt.from, tt.to, got, tt.want)
			}
		})
	}
}

func TestFulfillmentRequiresAddress(t *testing.T) {
	if !domain.FulfillmentDelivery.RequiresAddress() {
		t.Fatal("delivery must require an address")
	}
	if domain.FulfillmentPickup.RequiresAddress() || domain.FulfillmentRemote.RequiresAddress() {
		t.Fatal("pickup and remote must not require an address")
	}
}

func TestPublicToken(t *testing.T) {
	first, err := domain.NewPublicToken()
	if err != nil {
		t.Fatalf("NewPublicToken: %v", err)
	}
	second, err := domain.NewPublicToken()
	if err != nil {
		t.Fatalf("NewPublicToken: %v", err)
	}

	if len(first) != 43 { // 32 bytes in unpadded base64url
		t.Fatalf("token length = %d, want 43", len(first))
	}
	if first == second {
		t.Fatal("two generated tokens must differ")
	}
}
