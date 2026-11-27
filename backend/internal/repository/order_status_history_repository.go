package repository

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"officecom/backend/internal/domain"
)

type orderStatusHistoryRepository struct {
	db *gorm.DB
}

func newOrderStatusHistoryRepository(db *gorm.DB) *orderStatusHistoryRepository {
	return &orderStatusHistoryRepository{db: db}
}

func (r *orderStatusHistoryRepository) Create(ctx context.Context, history *domain.OrderStatusHistory) error {
	return wrapError("create order status history", r.db.WithContext(ctx).Create(history).Error)
}

func (r *orderStatusHistoryRepository) ListByOrderID(ctx context.Context, orderID uuid.UUID) ([]domain.OrderStatusHistory, error) {
	var history []domain.OrderStatusHistory
	err := r.db.WithContext(ctx).
		Preload("ChangedBy").
		Where("order_id = ?", orderID).
		Order("created_at ASC").
		Find(&history).
		Error
	if err != nil {
		return nil, wrapError("list order status history", err)
	}
	return history, nil
}
