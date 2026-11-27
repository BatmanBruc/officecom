package domain

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
)

// JSONB — произвольный JSON-объект для jsonb-колонок.
type JSONB json.RawMessage

// Value реализует driver.Valuer.
func (j JSONB) Value() (driver.Value, error) {
	if len(j) == 0 {
		return "{}", nil
	}
	if !json.Valid(j) {
		return nil, fmt.Errorf("invalid jsonb payload")
	}
	return string(j), nil
}

// Scan реализует sql.Scanner.
func (j *JSONB) Scan(value any) error {
	if value == nil {
		*j = nil
		return nil
	}

	switch v := value.(type) {
	case []byte:
		*j = append((*j)[:0], v...)
	case string:
		*j = append((*j)[:0], v...)
	default:
		return fmt.Errorf("scan jsonb: unsupported type %T", value)
	}
	return nil
}

// GormDataType сообщает GORM тип колонки.
func (JSONB) GormDataType() string {
	return "jsonb"
}

// MarshalJSON отдаёт JSON как есть, а не как base64.
func (j JSONB) MarshalJSON() ([]byte, error) {
	if len(j) == 0 {
		return []byte("{}"), nil
	}
	return j, nil
}

// UnmarshalJSON сохраняет исходный JSON.
func (j *JSONB) UnmarshalJSON(data []byte) error {
	*j = append((*j)[:0], data...)
	return nil
}
