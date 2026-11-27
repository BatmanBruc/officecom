package service

import (
	"errors"
	"fmt"

	"officecom/backend/internal/repository"
)

var (
	// ErrValidation — некорректные входные данные.
	ErrValidation = errors.New("service: validation")
	// ErrUnauthorized — неверные учётные данные или просроченная сессия.
	ErrUnauthorized = errors.New("service: unauthorized")
	// ErrForbidden — действие запрещено ролью или владельцем.
	ErrForbidden = errors.New("service: forbidden")
	// ErrConflict — состояние заказа не допускает действие.
	ErrConflict = errors.New("service: conflict")
	// ErrNotFound — заказ или пользователь не найден.
	ErrNotFound = errors.New("service: not found")
)

func invalid(format string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrValidation, fmt.Sprintf(format, args...))
}

func conflict(format string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrConflict, fmt.Sprintf(format, args...))
}

// mapRepositoryError приводит ошибки репозитория к ошибкам сервиса.
func mapRepositoryError(err error) error {
	if err == nil {
		return nil
	}
	switch {
	case errors.Is(err, repository.ErrNotFound):
		return ErrNotFound
	case errors.Is(err, repository.ErrConflict):
		return ErrConflict
	case errors.Is(err, repository.ErrInvalidReference):
		return ErrValidation
	default:
		return err
	}
}
