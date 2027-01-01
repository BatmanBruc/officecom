package service

import (
	"testing"

	"officecom/backend/internal/domain"
)

func TestBuildSelectedOptionsCalculatesPrice(t *testing.T) {
	service := &domain.Service{
		BasePrice: 100,
		Options: domain.ServiceOptions{
			{
				Key:      "model",
				Label:    "Модель",
				Type:     domain.OptionTypeSelect,
				Required: true,
				Choices: []domain.ServiceOptionChoice{
					{Value: "a", Label: "A", PriceDelta: 25},
				},
			},
			{
				Key:          "pages",
				Label:        "Страниц",
				Type:         domain.OptionTypeQuantity,
				Unit:         "шт",
				PricePerUnit: 2,
			},
		},
	}

	selected, unitPrice, err := buildSelectedOptions(service, map[string]string{
		"model": "a",
		"pages": "3",
	})
	if err != nil {
		t.Fatalf("buildSelectedOptions() error = %v", err)
	}
	if unitPrice != 375 {
		t.Fatalf("unitPrice = %v, want 375", unitPrice)
	}
	if len(selected) != 2 {
		t.Fatalf("selected = %+v", selected)
	}
	if selected[0].ValueLabel != "A" || selected[1].ValueLabel != "3 шт" {
		t.Fatalf("selected labels = %+v", selected)
	}
}

func TestBuildSelectedOptionsRequiresValue(t *testing.T) {
	service := &domain.Service{
		Options: domain.ServiceOptions{
			{
				Key:      "model",
				Label:    "Модель",
				Type:     domain.OptionTypeText,
				Required: true,
			},
		},
	}
	if _, _, err := buildSelectedOptions(service, map[string]string{}); err == nil {
		t.Fatal("required option must be rejected")
	}
}
