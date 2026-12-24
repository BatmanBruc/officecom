package repository

import (
	"context"
	"strings"

	"gorm.io/gorm"

	"officecom/backend/internal/domain"
)

type cashRegisterModelRepository struct {
	db *gorm.DB
}

func newCashRegisterModelRepository(db *gorm.DB) *cashRegisterModelRepository {
	return &cashRegisterModelRepository{db: db}
}

func (r *cashRegisterModelRepository) List(
	ctx context.Context,
	search string,
	limit int,
) ([]domain.CashRegisterModel, int64, error) {
	base := func() *gorm.DB {
		query := r.db.WithContext(ctx).Model(&domain.CashRegisterModel{})
		if value := strings.TrimSpace(search); value != "" {
			pattern := "%" + value + "%"
			query = query.Where(
				"(name ILIKE ? OR manufacturer ILIKE ? OR manufacturer_inn ILIKE ?)",
				pattern, pattern, pattern,
			)
		}
		return query
	}

	var total int64
	if err := base().Count(&total).Error; err != nil {
		return nil, 0, wrapError("count cash register models", err)
	}

	var items []domain.CashRegisterModel
	if err := base().
		Order("is_active DESC, name ASC").
		Limit(limit).
		Find(&items).
		Error; err != nil {
		return nil, 0, wrapError("list cash register models", err)
	}
	return items, total, nil
}
