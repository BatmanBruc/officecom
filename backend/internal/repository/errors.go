package repository

import "errors"

var (
	// ErrNotFound — запись не найдена.
	ErrNotFound = errors.New("repository: not found")
	// ErrConflict — конфликт уникальности или конкурентное изменение.
	ErrConflict = errors.New("repository: conflict")
	// ErrInvalidReference — ссылка на несуществующую сущность.
	ErrInvalidReference = errors.New("repository: invalid reference")
)
