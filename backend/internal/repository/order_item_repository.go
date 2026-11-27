package repository

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"officecom/backend/internal/domain"
)

type orderItemRepository struct {
	db *gorm.DB
}

func newOrderItemRepository(db *gorm.DB) *orderItemRepository {
	return &orderItemRepository{db: db}
}

func (r *orderItemRepository) Create(ctx context.Context, item *domain.OrderItem) error {
	return wrapError("create order item", r.db.WithContext(ctx).Omit("Service").Create(item).Error)
}

func (r *orderItemRepository) Update(ctx context.Context, item *domain.OrderItem) error {
	return wrapError("update order item", r.db.WithContext(ctx).Omit("Service").Save(item).Error)
}

func (r *orderItemRepository) FindByID(ctx context.Context, id uuid.UUID) (*domain.OrderItem, error) {
	var item domain.OrderItem
	err := r.db.WithContext(ctx).Preload("Service").First(&item, "id = ?", id).Error
	if err != nil {
		return nil, wrapError("find order item by id", err)
	}
	return &item, nil
}

func (r *orderItemRepository) ListByOrderID(ctx context.Context, orderID uuid.UUID) ([]domain.OrderItem, error) {
	var items []domain.OrderItem
	err := r.db.WithContext(ctx).
		Where("order_id = ?", orderID).
		Order("position ASC").
		Find(&items).
		Error
	if err != nil {
		return nil, wrapError("list order items", err)
	}
	return items, nil
}

func (r *orderItemRepository) Delete(ctx context.Context, id uuid.UUID) error {
	result := r.db.WithContext(ctx).Delete(&domain.OrderItem{}, "id = ?", id)
	if result.Error != nil {
		return wrapError("delete order item", result.Error)
	}
	if result.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}
