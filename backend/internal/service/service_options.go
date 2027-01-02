package service

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"officecom/backend/internal/domain"
)

func buildSelectedOptions(
	service *domain.Service,
	values map[string]string,
) (domain.SelectedOptions, float64, error) {
	definitions := make(map[string]domain.ServiceOption, len(service.Options))
	for _, option := range service.Options {
		definitions[option.Key] = option
	}

	for key := range values {
		if _, exists := definitions[key]; !exists {
			return nil, 0, invalid("неизвестная опция %q", key)
		}
	}

	selected := make(domain.SelectedOptions, 0, len(service.Options))
	unitPrice := service.BasePrice

	for _, option := range service.Options {
		raw := strings.TrimSpace(values[option.Key])
		if raw == "" {
			if option.Required {
				return nil, 0, invalid("опция %q обязательна", option.Label)
			}
			continue
		}

		switch option.Type {
		case domain.OptionTypeSelect:
			var selectedChoice *domain.ServiceOptionChoice
			for index := range option.Choices {
				if option.Choices[index].Value == raw {
					selectedChoice = &option.Choices[index]
					break
				}
			}
			if selectedChoice == nil {
				return nil, 0, invalid("недопустимое значение опции %q", option.Label)
			}
			unitPrice += selectedChoice.PriceDelta
			selected = append(selected, domain.SelectedOption{
				Key:        option.Key,
				Label:      option.Label,
				Value:      selectedChoice.Value,
				ValueLabel: selectedChoice.Label,
				PriceDelta: selectedChoice.PriceDelta,
			})

		case domain.OptionTypeBoolean:
			booleanValue, err := strconv.ParseBool(raw)
			if err != nil {
				return nil, 0, invalid("опция %q должна быть true или false", option.Label)
			}
			value, label := "false", "Нет"
			if booleanValue {
				value, label = "true", "Да"
			}
			selected = append(selected, domain.SelectedOption{
				Key:        option.Key,
				Label:      option.Label,
				Value:      value,
				ValueLabel: label,
			})

		case domain.OptionTypeNumber:
			if _, err := strconv.ParseFloat(raw, 64); err != nil {
				return nil, 0, invalid("опция %q должна быть числом", option.Label)
			}
			selected = append(selected, domain.SelectedOption{
				Key:        option.Key,
				Label:      option.Label,
				Value:      raw,
				ValueLabel: raw,
			})

		case domain.OptionTypeQuantity:
			value, err := strconv.ParseFloat(raw, 64)
			if err != nil || math.IsNaN(value) || math.IsInf(value, 0) {
				return nil, 0, invalid("опция %q должна быть числом", option.Label)
			}
			if option.Min != nil && value < *option.Min {
				return nil, 0, invalid("опция %q не может быть меньше %v", option.Label, *option.Min)
			}
			if option.Max != nil && value > *option.Max {
				return nil, 0, invalid("опция %q не может быть больше %v", option.Label, *option.Max)
			}
			selected = append(selected, domain.SelectedOption{
				Key:        option.Key,
				Label:      option.Label,
				Value:      raw,
				ValueLabel: fmt.Sprintf("%s %s", raw, option.Unit),
				Unit:       option.Unit,
			})

		case domain.OptionTypeText:
			selected = append(selected, domain.SelectedOption{
				Key:        option.Key,
				Label:      option.Label,
				Value:      raw,
				ValueLabel: raw,
			})

		default:
			return nil, 0, invalid("опция %q имеет неизвестный тип", option.Label)
		}
	}

	return selected, roundMoney(unitPrice), nil
}

func bindServiceQuantityOptions(
	service *domain.Service,
	values map[string]string,
	quantity int,
) map[string]string {
	bound := make(map[string]string, len(values)+len(service.Options))
	for key, value := range values {
		bound[key] = value
	}
	for _, option := range service.Options {
		if option.Type == domain.OptionTypeQuantity {
			bound[option.Key] = strconv.Itoa(quantity)
		}
	}
	return bound
}
