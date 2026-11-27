package domain_test

import (
	"testing"

	"officecom/backend/internal/domain"
)

func TestOrderItemsTotal(t *testing.T) {
	order := domain.Order{
		Items: []domain.OrderItem{
			{
				ServiceName: "Заправка картриджа",
				Quantity:    2,
				UnitPrice:   99900,
			},
			{
				ServiceName: "Настройка принтера",
				Quantity:    1,
				UnitPrice:   150000,
			},
		},
	}

	order.RecalculateTotal()

	if order.Items[0].TotalPrice != 199800 {
		t.Fatalf("first item total = %d, want 199800", order.Items[0].TotalPrice)
	}
	if order.Items[1].TotalPrice != 150000 {
		t.Fatalf("second item total = %d, want 150000", order.Items[1].TotalPrice)
	}
	if order.TotalPrice != 349800 {
		t.Fatalf("order total = %d, want 349800", order.TotalPrice)
	}
}
