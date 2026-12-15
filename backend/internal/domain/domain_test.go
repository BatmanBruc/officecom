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
		{"new to formed", domain.OrderStatusNew, domain.OrderStatusFormed, true},
		{"new to ready", domain.OrderStatusNew, domain.OrderStatusReady, false},
		{"new to completed", domain.OrderStatusNew, domain.OrderStatusCompleted, false},
		{"formed to ready", domain.OrderStatusFormed, domain.OrderStatusReady, true},
		{"formed to completed", domain.OrderStatusFormed, domain.OrderStatusCompleted, false},
		{"formed back to new", domain.OrderStatusFormed, domain.OrderStatusNew, false},
		{"ready to completed", domain.OrderStatusReady, domain.OrderStatusCompleted, true},
		{"ready back to formed", domain.OrderStatusReady, domain.OrderStatusFormed, true},
		{"completed is terminal", domain.OrderStatusCompleted, domain.OrderStatusReady, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.from.CanTransitionTo(tt.to); got != tt.want {
				t.Fatalf("CanTransitionTo(%q -> %q) = %v, want %v", tt.from, tt.to, got, tt.want)
			}
		})
	}
}

func TestTaskStatusTransitions(t *testing.T) {
	tests := []struct {
		name string
		from domain.TaskStatus
		to   domain.TaskStatus
		want bool
	}{
		{"created to postponed", domain.TaskStatusCreated, domain.TaskStatusPostponed, true},
		{"created to in_progress", domain.TaskStatusCreated, domain.TaskStatusInProgress, true},
		{"created to done", domain.TaskStatusCreated, domain.TaskStatusDone, false},
		{"postponed to in_progress", domain.TaskStatusPostponed, domain.TaskStatusInProgress, true},
		{"postponed to done", domain.TaskStatusPostponed, domain.TaskStatusDone, false},
		{"in_progress to postponed", domain.TaskStatusInProgress, domain.TaskStatusPostponed, true},
		{"in_progress to done", domain.TaskStatusInProgress, domain.TaskStatusDone, true},
		{"done to returned", domain.TaskStatusDone, domain.TaskStatusReturned, true},
		{"done to refused", domain.TaskStatusDone, domain.TaskStatusRefused, false},
		{"done to in_progress", domain.TaskStatusDone, domain.TaskStatusInProgress, false},
		{"refused to in_progress", domain.TaskStatusRefused, domain.TaskStatusInProgress, false},
		{"refused to returned", domain.TaskStatusRefused, domain.TaskStatusReturned, false},
		{"returned to in_progress", domain.TaskStatusReturned, domain.TaskStatusInProgress, true},
		{"returned to refused", domain.TaskStatusReturned, domain.TaskStatusRefused, false},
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
