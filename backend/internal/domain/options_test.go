package domain_test

import (
	"encoding/json"
	"testing"

	"officecom/backend/internal/domain"
)

func sampleServiceOptions() domain.ServiceOptions {
	return domain.ServiceOptions{
		{
			Key:      "model",
			Label:    "Модель",
			Type:     domain.OptionTypeSelect,
			Required: true,
			Choices: []domain.ServiceOptionChoice{
				{Value: "hp-ce285a", Label: "HP CE285A"},
				{Value: "canon-725", Label: "Canon 725", PriceDelta: 15000},
			},
		},
		{
			Key:         "comment",
			Label:       "Комментарий",
			Type:        domain.OptionTypeText,
			Required:    false,
			Placeholder: "Уточните детали",
		},
	}
}

func TestServiceOptionsJSONBRoundTrip(t *testing.T) {
	options := sampleServiceOptions()

	raw, err := options.Value()
	if err != nil {
		t.Fatalf("Value: %v", err)
	}
	text, ok := raw.(string)
	if !ok {
		t.Fatalf("Value returned %T, want string", raw)
	}

	var scanned domain.ServiceOptions
	if err := scanned.Scan(text); err != nil {
		t.Fatalf("Scan: %v", err)
	}

	if len(scanned) != 2 {
		t.Fatalf("len = %d, want 2", len(scanned))
	}
	if scanned[0].Key != "model" || scanned[0].Choices[1].PriceDelta != 15000 {
		t.Fatalf("unexpected round-trip result: %+v", scanned[0])
	}
}

func TestServiceOptionsEmptyValue(t *testing.T) {
	var options domain.ServiceOptions

	raw, err := options.Value()
	if err != nil {
		t.Fatalf("Value: %v", err)
	}
	if raw != "[]" {
		t.Fatalf("Value = %v, want []", raw)
	}

	var scanned domain.ServiceOptions
	if err := scanned.Scan([]byte(nil)); err != nil {
		t.Fatalf("Scan: %v", err)
	}
	if scanned == nil {
		t.Fatal("Scan must produce an empty non-nil slice")
	}
}

func TestServiceOptionsValidate(t *testing.T) {
	if err := sampleServiceOptions().Validate(); err != nil {
		t.Fatalf("valid options rejected: %v", err)
	}

	duplicate := domain.ServiceOptions{
		{Key: "model", Label: "Модель", Type: domain.OptionTypeText},
		{Key: "model", Label: "Ещё модель", Type: domain.OptionTypeText},
	}
	if err := duplicate.Validate(); err == nil {
		t.Fatal("duplicate key must be rejected")
	}

	emptySelect := domain.ServiceOptions{
		{Key: "model", Label: "Модель", Type: domain.OptionTypeSelect},
	}
	if err := emptySelect.Validate(); err == nil {
		t.Fatal("select without choices must be rejected")
	}

	badType := domain.ServiceOptions{
		{Key: "model", Label: "Модель", Type: "unknown"},
	}
	if err := badType.Validate(); err == nil {
		t.Fatal("unknown option type must be rejected")
	}
}

func TestSelectedOptionsPriceDeltaTotal(t *testing.T) {
	selected := domain.SelectedOptions{
		{Key: "model", Label: "Модель", Value: "canon-725", ValueLabel: "Canon 725", PriceDelta: 15000},
		{Key: "urgent", Label: "Срочно", Value: "true", PriceDelta: 50000},
	}

	if got := selected.PriceDeltaTotal(); got != 65000 {
		t.Fatalf("PriceDeltaTotal = %d, want 65000", got)
	}
}

func TestSelectedOptionsJSON(t *testing.T) {
	selected := domain.SelectedOptions{
		{Key: "model", Label: "Модель", Value: "hp-ce285a", ValueLabel: "HP CE285A"},
	}

	encoded, err := json.Marshal(selected)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	var decoded []map[string]any
	if err := json.Unmarshal(encoded, &decoded); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if len(decoded) != 1 || decoded[0]["key"] != "model" {
		t.Fatalf("unexpected JSON: %s", encoded)
	}
}
