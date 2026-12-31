package repository

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"officecom/backend/internal/domain"
)

const (
	// phoneMatchDigits — сколько последних цифр телефона сравниваем.
	phoneMatchDigits = 10
	// minPhoneSearchDigits — со скольки цифр запрос считается телефоном.
	minPhoneSearchDigits = 6
)

// searchDigits оставляет только цифры запроса.
func searchDigits(value string) string {
	var builder strings.Builder
	builder.Grow(len(value))
	for _, char := range value {
		if char >= '0' && char <= '9' {
			builder.WriteRune(char)
		}
	}
	return builder.String()
}

type orderRepository struct {
	db *gorm.DB
}

func newOrderRepository(db *gorm.DB) *orderRepository {
	return &orderRepository{db: db}
}

func (r *orderRepository) Create(ctx context.Context, order *domain.Order) error {
	return wrapError("create order", r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return r.createOrderTx(tx, order)
	}))
}

func (r *orderRepository) NextOrderNumber(ctx context.Context) (string, error) {
	var sequence int64
	if err := r.db.WithContext(ctx).
		Raw("SELECT nextval('order_number_seq')").
		Scan(&sequence).
		Error; err != nil {
		return "", wrapError("next order number", err)
	}
	return fmt.Sprintf("ORD-%06d", sequence), nil
}

func (r *orderRepository) ReplaceDraft(
	ctx context.Context,
	draftID uuid.UUID,
	order *domain.Order,
) error {
	return wrapError("replace draft order", r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("order_id = ?", draftID).Delete(&domain.OrderItem{}).Error; err != nil {
			return err
		}
		if err := tx.Where("order_id = ?", draftID).Delete(&domain.OrderEquipment{}).Error; err != nil {
			return err
		}
		if err := tx.Where("order_id = ?", draftID).Delete(&domain.OrderProduct{}).Error; err != nil {
			return err
		}
		if err := tx.Where("order_id = ?", draftID).Delete(&domain.Task{}).Error; err != nil {
			return err
		}
		if err := tx.Delete(&domain.Order{}, "id = ?", draftID).Error; err != nil {
			return err
		}
		order.ID = draftID
		return r.createOrderTx(tx, order)
	}))
}

func (r *orderRepository) createOrderTx(tx *gorm.DB, order *domain.Order) error {
	if order.ID == uuid.Nil {
		order.ID = uuid.New()
	}
	for index := range order.Items {
		order.Items[index].OrderID = order.ID
	}
	for index := range order.Equipment {
		order.Equipment[index].OrderID = order.ID
	}
	for index := range order.StatusHistory {
		order.StatusHistory[index].OrderID = order.ID
	}

	if err := tx.
		Omit("Client", "Manager", "Engineer", "Items.Service", "Equipment", "Products", "Tasks", "Returns", "StatusHistory").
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
	for index := range order.Equipment {
		order.Equipment[index].OrderID = order.ID
		if err := tx.Create(&order.Equipment[index]).Error; err != nil {
			return err
		}
	}
	for index := range order.Products {
		order.Products[index].OrderID = order.ID
		if err := tx.Create(&order.Products[index]).Error; err != nil {
			return err
		}
	}
	for index := range order.Tasks {
		task := &order.Tasks[index]
		task.OrderID = &order.ID
		if err := tx.
			Omit("Order", "Engineer", "Equipment", "Services", "Products").
			Create(task).
			Error; err != nil {
			return err
		}
		if err := createTaskLinks(tx, task); err != nil {
			return err
		}
	}
	return recalculateOrderTotal(tx, order.ID)
}

func (r *orderRepository) Update(ctx context.Context, order *domain.Order) error {
	return wrapError("update order", r.db.WithContext(ctx).
		Omit("Client", "Manager", "Engineer", "Items", "Tasks", "Equipment", "Products", "Returns", "StatusHistory").
		Save(order).
		Error)
}

func (r *orderRepository) UpdateItem(ctx context.Context, item *domain.OrderItem) error {
	return wrapError("update order item", r.db.WithContext(ctx).Save(item).Error)
}

func (r *orderRepository) UpdateItemPrice(
	ctx context.Context,
	item *domain.OrderItem,
) error {
	return wrapError("update order item price", r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&domain.OrderItem{}).
			Where("id = ?", item.ID).
			Updates(map[string]any{
				"unit_price":               item.UnitPrice,
				"total_price":              item.TotalPrice,
				"initial_unit_price":       item.InitialUnitPrice,
				"price_adjustment_comment": item.PriceAdjustmentComment,
				"price_adjusted_at":        item.PriceAdjustedAt,
			}).Error; err != nil {
			return err
		}
		return recalculateOrderTotal(tx, item.OrderID)
	}))
}

func (r *orderRepository) UpdateEquipment(ctx context.Context, order *domain.Order) error {
	return wrapError("update order equipment", r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.
			Omit("Client", "Manager", "Engineer", "Items", "Tasks", "Equipment", "Products", "Returns", "StatusHistory").
			Save(order).
			Error; err != nil {
			return err
		}
		if err := tx.Where("order_id = ?", order.ID).Delete(&domain.OrderEquipment{}).Error; err != nil {
			return err
		}
		for index := range order.Equipment {
			order.Equipment[index].ID = uuid.New()
			order.Equipment[index].OrderID = order.ID
			if err := tx.Create(&order.Equipment[index]).Error; err != nil {
				return err
			}
		}
		return nil
	}))
}

func (r *orderRepository) AddEquipment(
	ctx context.Context,
	equipment *domain.OrderEquipment,
) error {
	if equipment.ID == uuid.Nil {
		equipment.ID = uuid.New()
	}
	return wrapError("add order equipment", r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var count int64
		if err := tx.Model(&domain.OrderEquipment{}).
			Where("order_id = ? AND barcode = ?", equipment.OrderID, equipment.Barcode).
			Count(&count).
			Error; err != nil {
			return err
		}
		if count > 0 {
			return nil
		}
		return tx.Create(equipment).Error
	}))
}

func (r *orderRepository) AddProduct(
	ctx context.Context,
	product *domain.OrderProduct,
) error {
	if product.ID == uuid.Nil {
		product.ID = uuid.New()
	}
	return wrapError("add order product", r.db.WithContext(ctx).Create(product).Error)
}

func (r *orderRepository) AddPaymentOperation(
	ctx context.Context,
	operation *domain.OrderPaymentOperation,
) error {
	return wrapError("add order payment operation", r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if operation.Kind == domain.PaymentOperationPayment {
			if err := tx.Model(&domain.Order{}).
				Where("id = ?", operation.OrderID).
				UpdateColumn("paid_amount", gorm.Expr("paid_amount + ?", operation.Amount)).
				Error; err != nil {
				return err
			}
		}
		if err := tx.Create(operation).Error; err != nil {
			return err
		}
		return recalculateOrderTotal(tx, operation.OrderID)
	}))
}

func (r *orderRepository) AddExtraCharge(
	ctx context.Context,
	extra *domain.OrderExtraCharge,
) error {
	return wrapError("add order extra charge", r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if extra.ID == uuid.Nil {
			extra.ID = uuid.New()
		}
		if err := tx.Create(extra).Error; err != nil {
			return err
		}
		return recalculateOrderTotal(tx, extra.OrderID)
	}))
}

func (r *orderRepository) DeleteExtraCharge(
	ctx context.Context,
	orderID, extraID uuid.UUID,
) error {
	return wrapError("delete order extra charge", r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		result := tx.Where("order_id = ? AND id = ?", orderID, extraID).
			Delete(&domain.OrderExtraCharge{})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return ErrNotFound
		}
		return recalculateOrderTotal(tx, orderID)
	}))
}

func (r *orderRepository) UpdateProduct(
	ctx context.Context,
	product *domain.OrderProduct,
) error {
	return wrapError("update order product", r.db.WithContext(ctx).Save(product).Error)
}

func (r *orderRepository) FindProduct(
	ctx context.Context,
	orderID, productID uuid.UUID,
) (*domain.OrderProduct, error) {
	var item domain.OrderProduct
	if err := r.db.WithContext(ctx).
		Where("id = ? AND order_id = ?", productID, orderID).
		First(&item).
		Error; err != nil {
		return nil, wrapError("find order product", err)
	}
	return &item, nil
}

func (r *orderRepository) DeleteProduct(
	ctx context.Context,
	product *domain.OrderProduct,
) error {
	return wrapError("delete order product", r.db.WithContext(ctx).
		Delete(&domain.OrderProduct{}, "id = ?", product.ID).
		Error)
}

func (r *orderRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return wrapError("delete order", r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// tasks.order_id объявлен ON DELETE SET NULL, поэтому задачи удаляем явно:
		// иначе они превратятся в бесхозные «импортированные».
		if err := tx.Delete(&domain.Task{}, "order_id = ?", id).Error; err != nil {
			return err
		}
		// Товары, возвраты, оборудование и история уходят каскадом.
		return tx.Delete(&domain.Order{}, "id = ?", id).Error
	}))
}

func (r *orderRepository) RecalculateTotal(ctx context.Context, orderID uuid.UUID) error {
	return wrapError("recalculate order total", r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return recalculateOrderTotal(tx, orderID)
	}))
}

func (r *orderRepository) UpdateWithItems(ctx context.Context, order *domain.Order) error {
	return wrapError("update order with items", r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.
			Omit("Client", "Manager", "Engineer", "Items", "Tasks", "Equipment", "Products", "Returns", "StatusHistory").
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
		return recalculateOrderTotal(tx, order.ID)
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
			Omit("Client", "Manager", "Engineer", "Items", "Tasks", "Equipment", "Products", "Returns", "StatusHistory").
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
		if filter.TaskEngineerID != nil {
			query = query.Where(
				"EXISTS (SELECT 1 FROM tasks t WHERE t.order_id = orders.id AND t.engineer_id = ? AND t.status <> 'returned')",
				*filter.TaskEngineerID,
			)
		}
		if filter.IsAsap != nil {
			query = query.Where("is_asap = ?", *filter.IsAsap)
		}
		if filter.DateFrom != nil {
			query = query.Where("orders.created_at >= ?", *filter.DateFrom)
		}
		if filter.DateTo != nil {
			query = query.Where("orders.created_at < ?", filter.DateTo.AddDate(0, 0, 1))
		}
		if filter.ServiceID != nil {
			query = query.Where(
				"EXISTS (SELECT 1 FROM order_items WHERE order_items.order_id = orders.id AND order_items.service_id = ?)",
				*filter.ServiceID,
			)
		}
		if search := strings.TrimSpace(filter.Search); search != "" {
			pattern := "%" + search + "%"
			conditions := []string{
				`orders.external_id ILIKE ?`,
				`orders.number ILIKE ?`,
				`orders.master ILIKE ?`,
				`orders.id::text ILIKE ?`,
				`orders.contact_name ILIKE ?`,
				`orders.contact_phone ILIKE ?`,
				`EXISTS (
					SELECT 1 FROM users
					WHERE users.id = orders.client_id
					  AND (
						users.last_name ILIKE ? OR users.first_name ILIKE ? OR
						users.middle_name ILIKE ? OR users.email ILIKE ? OR users.phone ILIKE ? OR
						concat_ws(' ', users.last_name, users.first_name, users.middle_name) ILIKE ? OR
						concat_ws(' ', users.first_name, users.last_name, users.middle_name) ILIKE ?
					  )
				)`,
				`EXISTS (
					SELECT 1 FROM order_equipments
					WHERE order_equipments.order_id = orders.id
					  AND (
						order_equipments.name ILIKE ? OR order_equipments.model ILIKE ? OR
						order_equipments.serial_number ILIKE ? OR order_equipments.barcode ILIKE ?
					  )
				)`,
			}
			args := []any{
				pattern, pattern, pattern, pattern, pattern, pattern,
				pattern, pattern, pattern, pattern, pattern, pattern, pattern,
				pattern, pattern, pattern, pattern,
			}
			// Телефон ищем по цифрам: формат ввода не должен влиять на результат.
			if digits := searchDigits(search); len(digits) >= minPhoneSearchDigits {
				if len(digits) > phoneMatchDigits {
					digits = digits[len(digits)-phoneMatchDigits:]
				}
				phonePattern := "%" + digits + "%"
				conditions = append(
					conditions,
					`right(regexp_replace(orders.contact_phone, '[^0-9]', '', 'g'), 10) LIKE ?`,
					`EXISTS (
						SELECT 1 FROM users
						WHERE users.id = orders.client_id
						  AND right(regexp_replace(users.phone, '[^0-9]', '', 'g'), 10) LIKE ?
					)`,
				)
				args = append(args, phonePattern, phonePattern)
			}
			query = query.Where("("+strings.Join(conditions, " OR ")+")", args...)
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
		Preload("Equipment").
		Preload("Equipment.Type").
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
		Preload("Tasks", func(query *gorm.DB) *gorm.DB {
			return query.Order("position ASC, created_at ASC")
		}).
		Preload("Tasks.Engineer").
		Preload("Tasks.Equipment").
		Preload("Tasks.Services").
		Preload("Tasks.Services.Service").
		Preload("Tasks.Products", func(query *gorm.DB) *gorm.DB {
			return query.Preload("ProductType")
		}).
		Preload("Tasks.Products.Product").
		Preload("Equipment").
		Preload("Equipment.Type").
		Preload("Products").
		Preload("Products.Product").
		Preload("Products.Product.ProductType").
		Preload("Products.Equipment").
		Preload("Returns", func(query *gorm.DB) *gorm.DB {
			return query.Order("created_at DESC")
		}).
		Preload("Payments", func(query *gorm.DB) *gorm.DB {
			return query.Preload("CreatedBy").Order("created_at DESC")
		}).
		Preload("ExtraCharges", func(query *gorm.DB) *gorm.DB {
			return query.Preload("CreatedBy").Order("created_at ASC")
		}).
		Preload("StatusHistory", func(query *gorm.DB) *gorm.DB {
			return query.Order("created_at DESC")
		}).
		Preload("StatusHistory.ChangedBy")
}
