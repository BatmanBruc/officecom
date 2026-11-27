package repository

import (
	"errors"
	"fmt"

	"gorm.io/gorm"
)

// wrapError приводит ошибки GORM к ошибкам пакета.
func wrapError(op string, err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return ErrNotFound
	}
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return ErrConflict
	}
	return fmt.Errorf("%s: %w", op, err)
}
