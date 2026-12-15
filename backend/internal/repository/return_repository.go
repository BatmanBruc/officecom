package repository

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"officecom/backend/internal/domain"
)

type returnRepository struct {
	db *gorm.DB
}

func newReturnRepository(db *gorm.DB) *returnRepository {
	return &returnRepository{db: db}
}

func (r *returnRepository) Create(ctx context.Context, item *domain.OrderReturn) error {
	return wrapError("create order return", r.db.WithContext(ctx).Create(item).Error)
}

func (r *returnRepository) Update(ctx context.Context, item *domain.OrderReturn) error {
	return wrapError("update order return", r.db.WithContext(ctx).
		Omit("Order", "CreatedBy").
		Save(item).
		Error)
}

func (r *returnRepository) FindByID(ctx context.Context, id uuid.UUID) (*domain.OrderReturn, error) {
	var item domain.OrderReturn
	if err := r.db.WithContext(ctx).First(&item, "id = ?", id).Error; err != nil {
		return nil, wrapError("find order return", err)
	}
	return &item, nil
}

func (r *returnRepository) FindLatestByTask(ctx context.Context, taskID uuid.UUID) (*domain.OrderReturn, error) {
	var item domain.OrderReturn
	if err := r.db.WithContext(ctx).
		Where("target_type = ? AND task_id = ?", domain.ReturnTargetTask, taskID).
		Order("created_at DESC").
		First(&item).
		Error; err != nil {
		return nil, wrapError("find latest task return", err)
	}
	return &item, nil
}

func (r *returnRepository) FindByOrderProduct(ctx context.Context, orderProductID uuid.UUID) (*domain.OrderReturn, error) {
	var item domain.OrderReturn
	if err := r.db.WithContext(ctx).
		Where("target_type = ? AND order_product_id = ?", domain.ReturnTargetProduct, orderProductID).
		Order("created_at DESC").
		First(&item).
		Error; err != nil {
		return nil, wrapError("find product return", err)
	}
	return &item, nil
}

func (r *returnRepository) ListByOrder(ctx context.Context, orderID uuid.UUID) ([]domain.OrderReturn, error) {
	var items []domain.OrderReturn
	if err := r.db.WithContext(ctx).
		Where("order_id = ?", orderID).
		Order("created_at DESC").
		Find(&items).
		Error; err != nil {
		return nil, wrapError("list order returns", err)
	}
	return items, nil
}
