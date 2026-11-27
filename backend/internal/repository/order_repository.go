package repository

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"officecom/backend/internal/domain"
)

type orderRepository struct {
	db *gorm.DB
}

func newOrderRepository(db *gorm.DB) *orderRepository {
	return &orderRepository{db: db}
}

func (r *orderRepository) Create(ctx context.Context, order *domain.Order) error {
	if order.ID == uuid.Nil {
		order.ID = uuid.New()
	}
	for index := range order.Items {
		order.Items[index].OrderID = order.ID
	}
	for index := range order.StatusHistory {
		order.StatusHistory[index].OrderID = order.ID
	}

	return wrapError("create order", r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.
			Omit("Client", "Manager", "Engineer", "Items.Service", "StatusHistory").
			Create(order).
			Error; err != nil {
			return err
		}
		for index := range order.StatusHistory {
			order.StatusHistory[index].OrderID = order.ID
			if err := tx.Omit("ChangedBy").Create(&order.StatusHistory[index]).Error; err != nil {
				return err
			}
		}
		return nil
	}))
}

func (r *orderRepository) Update(ctx context.Context, order *domain.Order) error {
	return wrapError("update order", r.db.WithContext(ctx).
		Omit("Client", "Manager", "Engineer", "Items", "StatusHistory").
		Save(order).
		Error)
}

func (r *orderRepository) UpdateItem(ctx context.Context, item *domain.OrderItem) error {
	return wrapError("update order item", r.db.WithContext(ctx).Save(item).Error)
}

func (r *orderRepository) UpdateWithItems(ctx context.Context, order *domain.Order) error {
	return wrapError("update order with items", r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.
			Omit("Client", "Manager", "Engineer", "Items", "StatusHistory").
			Save(order).
			Error; err != nil {
			return err
		}

		if err := tx.Where("order_id = ?", order.ID).Delete(&domain.OrderItem{}).Error; err != nil {
			return err
		}

		for index := range order.Items {
			order.Items[index].ID = uuid.New()
			order.Items[index].OrderID = order.ID
			if err := tx.Omit("Service").Create(&order.Items[index]).Error; err != nil {
				return err
			}
		}
		return nil
	}))
}

func (r *orderRepository) UpdateWithHistory(
	ctx context.Context,
	order *domain.Order,
	history *domain.OrderStatusHistory,
) error {
	if history.OrderID == uuid.Nil {
		history.OrderID = order.ID
	}

	return wrapError("update order with history", r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.
			Omit("Client", "Manager", "Engineer", "Items", "StatusHistory").
			Save(order).
			Error; err != nil {
			return err
		}
		return tx.Omit("ChangedBy").Create(history).Error
	}))
}

func (r *orderRepository) FindByID(ctx context.Context, id uuid.UUID) (*domain.Order, error) {
	var order domain.Order
	err := r.orderWithDetails(r.db.WithContext(ctx)).
		First(&order, "id = ?", id).
		Error
	if err != nil {
		return nil, wrapError("find order by id", err)
	}
	return &order, nil
}

func (r *orderRepository) FindByPublicToken(ctx context.Context, token string) (*domain.Order, error) {
	var order domain.Order
	err := r.orderWithDetails(r.db.WithContext(ctx)).
		Where("public_token = ?", token).
		First(&order).
		Error
	if err != nil {
		return nil, wrapError("find order by public token", err)
	}
	return &order, nil
}

func (r *orderRepository) List(ctx context.Context, filter OrderFilter) ([]domain.Order, int64, error) {
	base := func() *gorm.DB {
		query := r.db.WithContext(ctx).Model(&domain.Order{})

		if filter.Status != nil {
			query = query.Where("status = ?", *filter.Status)
		}
		if filter.ClientID != nil {
			query = query.Where("client_id = ?", *filter.ClientID)
		}
		if filter.EngineerID != nil {
			query = query.Where("engineer_id = ?", *filter.EngineerID)
		}
		if filter.IsAsap != nil {
			query = query.Where("is_asap = ?", *filter.IsAsap)
		}
		if filter.ServiceID != nil {
			query = query.Where(
				"EXISTS (SELECT 1 FROM order_items WHERE order_items.order_id = orders.id AND order_items.service_id = ?)",
				*filter.ServiceID,
			)
		}
		return query
	}

	var total int64
	if err := base().Count(&total).Error; err != nil {
		return nil, 0, wrapError("count orders", err)
	}

	limit, offset := filter.Page.normalize()
	var orders []domain.Order
	err := base().
		Preload("Client").
		Preload("Engineer").
		Preload("Items", func(db *gorm.DB) *gorm.DB {
			return db.Order("position ASC")
		}).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&orders).
		Error
	if err != nil {
		return nil, 0, wrapError("list orders", err)
	}
	return orders, total, nil
}

func (r *orderRepository) AddStatusHistory(ctx context.Context, history *domain.OrderStatusHistory) error {
	return wrapError("add order status history", r.db.WithContext(ctx).Create(history).Error)
}

func (r *orderRepository) orderWithDetails(db *gorm.DB) *gorm.DB {
	return db.
		Preload("Client").
		Preload("Manager").
		Preload("Engineer").
		Preload("Items", func(query *gorm.DB) *gorm.DB {
			return query.Order("position ASC")
		}).
		Preload("Items.Service").
		Preload("StatusHistory", func(query *gorm.DB) *gorm.DB {
			return query.Order("created_at ASC")
		}).
		Preload("StatusHistory.ChangedBy")
}
