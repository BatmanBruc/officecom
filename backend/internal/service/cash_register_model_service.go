package service

import (
	"context"

	"officecom/backend/internal/domain"
	"officecom/backend/internal/repository"
)

// CashRegisterModelService — справочник моделей ККТ.
type CashRegisterModelService struct {
	models repository.CashRegisterModelRepository
}

// NewCashRegisterModelService создаёт сервис справочника моделей ККТ.
func NewCashRegisterModelService(
	models repository.CashRegisterModelRepository,
) *CashRegisterModelService {
	return &CashRegisterModelService{models: models}
}

// List возвращает модели ККТ по поиску.
func (s *CashRegisterModelService) List(
	ctx context.Context,
	search string,
	limit int,
) ([]domain.CashRegisterModel, int64, error) {
	if limit <= 0 {
		limit = 4
	}
	if limit > 100 {
		limit = 100
	}
	return s.models.List(ctx, search, limit)
}
