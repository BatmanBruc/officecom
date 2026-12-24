package service

import (
	"encoding/json"
	"strconv"
	"strings"
	"time"

	"officecom/backend/internal/domain"
)

// normalizeTaskTypeAttributes проверяет и сохраняет значения кастомных полей
// в формате, пригодном для JSONB.
func normalizeTaskTypeAttributes(
	taskType *domain.TaskType,
	input map[string]any,
) (domain.JSONB, error) {
	values := make(map[string]any)
	for _, field := range taskType.Fields {
		if !field.IsActive {
			continue
		}
		raw, exists := input[field.FieldKey]
		switch field.DataType {
		case "bool":
			checked := false
			if exists && raw != nil {
				value, ok := raw.(bool)
				if !ok {
					return nil, invalid("поле «%s» должно быть галочкой", field.Label)
				}
				checked = value
			}
			if field.Required && !checked {
				return nil, invalid("отметьте поле «%s»", field.Label)
			}
			values[field.FieldKey] = checked
		case "text", "cash_register_model", "phone":
			text := ""
			if exists && raw != nil {
				value, ok := raw.(string)
				if !ok {
					return nil, invalid("поле «%s» должно быть строкой", field.Label)
				}
				text = strings.TrimSpace(value)
			}
			if field.Required && text == "" {
				return nil, invalid("заполните поле «%s»", field.Label)
			}
			if len([]rune(text)) > 2000 {
				return nil, invalid("поле «%s» слишком длинное", field.Label)
			}
			values[field.FieldKey] = text
		case "select":
			text := ""
			if exists && raw != nil {
				value, ok := raw.(string)
				if !ok {
					return nil, invalid("поле «%s» должно быть строкой", field.Label)
				}
				text = strings.TrimSpace(value)
			}
			if text == "" {
				if field.Required {
					return nil, invalid("выберите значение поля «%s»", field.Label)
				}
			} else {
				allowed := false
				for _, option := range field.Options {
					if option.IsActive && option.Value == text {
						allowed = true
						break
					}
				}
				if !allowed {
					return nil, invalid("недопустимое значение поля «%s»", field.Label)
				}
			}
			values[field.FieldKey] = text
		case "number":
			if !exists || raw == nil {
				if field.Required {
					return nil, invalid("заполните поле «%s»", field.Label)
				}
				values[field.FieldKey] = ""
				continue
			}
			switch value := raw.(type) {
			case float64:
				values[field.FieldKey] = value
			case float32:
				values[field.FieldKey] = float64(value)
			case int:
				values[field.FieldKey] = float64(value)
			case int64:
				values[field.FieldKey] = float64(value)
			case string:
				text := strings.TrimSpace(value)
				if text == "" {
					if field.Required {
						return nil, invalid("заполните поле «%s»", field.Label)
					}
					values[field.FieldKey] = ""
					continue
				}
				number, err := strconv.ParseFloat(strings.ReplaceAll(text, ",", "."), 64)
				if err != nil {
					return nil, invalid("поле «%s» должно быть числом", field.Label)
				}
				values[field.FieldKey] = number
			default:
				return nil, invalid("поле «%s» должно быть числом", field.Label)
			}
		case "date":
			text := ""
			if exists && raw != nil {
				value, ok := raw.(string)
				if !ok {
					return nil, invalid("поле «%s» должно быть датой", field.Label)
				}
				text = strings.TrimSpace(value)
			}
			if text == "" {
				if field.Required {
					return nil, invalid("заполните поле «%s»", field.Label)
				}
			} else if _, err := time.Parse("2006-01-02", text); err != nil {
				return nil, invalid("поле «%s» должно быть датой", field.Label)
			}
			values[field.FieldKey] = text
		}
	}
	if taskType.Code == "cash_register_registration" {
		if raw, exists := input["workflow_steps"]; exists && raw != nil {
			text, ok := raw.(string)
			if !ok {
				return nil, invalid("некорректные данные шагов задачи")
			}
			if len(text) > 8000 {
				return nil, invalid("данные шагов задачи слишком длинные")
			}
			if text != "" {
				if !json.Valid([]byte(text)) {
					return nil, invalid("некорректные данные шагов задачи")
				}
				values["workflow_steps"] = text
			}
		}
	}
	raw, err := json.Marshal(values)
	if err != nil {
		return nil, invalid("не удалось сохранить поля задачи")
	}
	return domain.JSONB(raw), nil
}
