package domain

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
)

// OptionType — тип значения опции услуги.
type OptionType string

const (
	OptionTypeSelect   OptionType = "select"
	OptionTypeText     OptionType = "text"
	OptionTypeNumber   OptionType = "number"
	OptionTypeBoolean  OptionType = "boolean"
	OptionTypeQuantity OptionType = "quantity"
)

// Valid сообщает, поддерживается ли тип опции.
func (t OptionType) Valid() bool {
	switch t {
	case OptionTypeSelect, OptionTypeText, OptionTypeNumber, OptionTypeBoolean, OptionTypeQuantity:
		return true
	default:
		return false
	}
}

// ServiceOption — описание одной опции услуги.
type ServiceOption struct {
	Key         string                `json:"key"`
	Label       string                `json:"label"`
	Type        OptionType            `json:"type"`
	Required    bool                  `json:"required"`
	Placeholder string                `json:"placeholder,omitempty"`
	Choices     []ServiceOptionChoice `json:"choices,omitempty"`

	// Поля расчётной опции quantity.
	Unit         string   `json:"unit,omitempty"`
	PricePerUnit float64  `json:"price_per_unit,omitempty"`
	Min          *float64 `json:"min,omitempty"`
	Max          *float64 `json:"max,omitempty"`
	Step         *float64 `json:"step,omitempty"`
}

// ServiceOptionChoice — допустимое значение опции типа select.
type ServiceOptionChoice struct {
	Value      string  `json:"value"`
	Label      string  `json:"label"`
	PriceDelta float64 `json:"price_delta,omitempty"`
}

// ServiceOptions — схема опций услуги. Хранится в services.options (jsonb).
type ServiceOptions []ServiceOption

// Value реализует driver.Valuer.
func (o ServiceOptions) Value() (driver.Value, error) {
	if o == nil {
		return "[]", nil
	}
	data, err := json.Marshal(o)
	if err != nil {
		return nil, fmt.Errorf("marshal service options: %w", err)
	}
	return string(data), nil
}

// Scan реализует sql.Scanner.
func (o *ServiceOptions) Scan(value any) error {
	if value == nil {
		*o = nil
		return nil
	}

	var data []byte
	switch v := value.(type) {
	case []byte:
		data = v
	case string:
		data = []byte(v)
	default:
		return fmt.Errorf("scan service options: unsupported type %T", value)
	}

	if len(data) == 0 {
		*o = ServiceOptions{}
		return nil
	}
	return json.Unmarshal(data, o)
}

// GormDataType сообщает GORM тип колонки.
func (ServiceOptions) GormDataType() string {
	return "jsonb"
}

// Validate проверяет схему опций: уникальные ключи, подписи и корректные
// варианты выбора для select.
func (o ServiceOptions) Validate() error {
	keys := make(map[string]struct{}, len(o))

	for i, option := range o {
		if option.Key == "" {
			return fmt.Errorf("option %d: key is required", i)
		}
		if _, exists := keys[option.Key]; exists {
			return fmt.Errorf("option %q: duplicate key", option.Key)
		}
		keys[option.Key] = struct{}{}

		if option.Label == "" {
			return fmt.Errorf("option %q: label is required", option.Key)
		}
		if !option.Type.Valid() {
			return fmt.Errorf("option %q: unsupported type %q", option.Key, option.Type)
		}

		if option.Type != OptionTypeSelect {
			if option.Type == OptionTypeQuantity {
				if option.Unit == "" {
					return fmt.Errorf("option %q: unit is required for quantity", option.Key)
				}
				if option.PricePerUnit < 0 {
					return fmt.Errorf("option %q: price_per_unit cannot be negative", option.Key)
				}
				if option.Min != nil && *option.Min < 0 {
					return fmt.Errorf("option %q: min cannot be negative", option.Key)
				}
				if option.Max != nil && *option.Max < 0 {
					return fmt.Errorf("option %q: max cannot be negative", option.Key)
				}
				if option.Min != nil && option.Max != nil && *option.Max < *option.Min {
					return fmt.Errorf("option %q: max must be greater than or equal to min", option.Key)
				}
				if option.Step != nil && *option.Step <= 0 {
					return fmt.Errorf("option %q: step must be positive", option.Key)
				}
			}
			continue
		}
		if len(option.Choices) == 0 {
			return fmt.Errorf("option %q: select requires at least one choice", option.Key)
		}

		values := make(map[string]struct{}, len(option.Choices))
		for j, choice := range option.Choices {
			if choice.Value == "" {
				return fmt.Errorf("option %q: choice %d has empty value", option.Key, j)
			}
			if _, exists := values[choice.Value]; exists {
				return fmt.Errorf("option %q: duplicate choice %q", option.Key, choice.Value)
			}
			values[choice.Value] = struct{}{}
			if choice.Label == "" {
				return fmt.Errorf("option %q: choice %q has empty label", option.Key, choice.Value)
			}
		}
	}

	return nil
}

// SelectedOption — выбранное значение опции в заказе.
//
// Label и ValueLabel сохраняются как снимок: если каталог изменится, история
// заказа останется читаемой.
type SelectedOption struct {
	Key          string  `json:"key"`
	Label        string  `json:"label"`
	Value        string  `json:"value"`
	ValueLabel   string  `json:"value_label,omitempty"`
	PriceDelta   float64 `json:"price_delta,omitempty"`
	Unit         string  `json:"unit,omitempty"`
	PricePerUnit float64 `json:"price_per_unit,omitempty"`
}

// SelectedOptions — выбранные опции услуги задачи. Хранится в
// task_services.options (jsonb).
type SelectedOptions []SelectedOption

// Value реализует driver.Valuer.
func (o SelectedOptions) Value() (driver.Value, error) {
	if o == nil {
		return "[]", nil
	}
	data, err := json.Marshal(o)
	if err != nil {
		return nil, fmt.Errorf("marshal selected options: %w", err)
	}
	return string(data), nil
}

// Scan реализует sql.Scanner.
func (o *SelectedOptions) Scan(value any) error {
	if value == nil {
		*o = nil
		return nil
	}

	var data []byte
	switch v := value.(type) {
	case []byte:
		data = v
	case string:
		data = []byte(v)
	default:
		return fmt.Errorf("scan selected options: unsupported type %T", value)
	}

	if len(data) == 0 {
		*o = SelectedOptions{}
		return nil
	}
	return json.Unmarshal(data, o)
}

// GormDataType сообщает GORM тип колонки.
func (SelectedOptions) GormDataType() string {
	return "jsonb"
}

// PriceDeltaTotal — суммарная надбавка к базовой цене за выбранные опции.
func (o SelectedOptions) PriceDeltaTotal() float64 {
	var total float64
	for _, option := range o {
		total += option.PriceDelta
	}
	return total
}
