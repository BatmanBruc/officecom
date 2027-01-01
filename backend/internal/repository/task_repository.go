package repository

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"officecom/backend/internal/domain"
)

type taskRepository struct {
	db *gorm.DB
}

func newTaskRepository(db *gorm.DB) *taskRepository {
	return &taskRepository{db: db}
}

func (r *taskRepository) Create(ctx context.Context, task *domain.Task) error {
	return wrapError("create task", r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.
			Omit("Order", "Engineer", "Equipment", "Services", "Products", "Returns").
			Create(task).
			Error; err != nil {
			return err
		}
		if err := createTaskLinks(tx, task); err != nil {
			return err
		}
		if task.OrderID != nil {
			return recalculateOrderTotal(tx, *task.OrderID)
		}
		return nil
	}))
}

func (r *taskRepository) Update(ctx context.Context, task *domain.Task) error {
	return wrapError("update task", r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.
			Omit("Order", "Engineer", "Equipment", "Services", "Products", "Returns").
			Save(task).
			Error; err != nil {
			return err
		}
		if err := tx.Where("task_id = ?", task.ID).Delete(&domain.TaskEquipment{}).Error; err != nil {
			return err
		}
		if err := tx.Where("task_id = ?", task.ID).Delete(&domain.TaskServiceItem{}).Error; err != nil {
			return err
		}
		if err := tx.Where("task_id = ?", task.ID).Delete(&domain.TaskProductItem{}).Error; err != nil {
			return err
		}
		if err := createTaskLinks(tx, task); err != nil {
			return err
		}
		if task.OrderID != nil {
			return recalculateOrderTotal(tx, *task.OrderID)
		}
		return nil
	}))
}

func (r *taskRepository) AssignEngineerByOrder(
	ctx context.Context,
	orderID, engineerID uuid.UUID,
) error {
	err := r.db.WithContext(ctx).
		Model(&domain.Task{}).
		Where("order_id = ?", orderID).
		Update("engineer_id", engineerID).
		Error
	return wrapError("assign order engineer to tasks", err)
}

func (r *taskRepository) FindByID(ctx context.Context, id uuid.UUID) (*domain.Task, error) {
	var task domain.Task
	err := r.taskWithDetails(r.db.WithContext(ctx)).
		First(&task, "tasks.id = ?", id).
		Error
	if err != nil {
		return nil, wrapError("find task", err)
	}
	return &task, nil
}

func (r *taskRepository) List(
	ctx context.Context,
	filter TaskFilter,
) ([]domain.Task, int64, error) {
	base := func() *gorm.DB {
		query := r.db.WithContext(ctx).Model(&domain.Task{})
		if filter.OrderID != nil {
			query = query.Where("tasks.order_id = ?", *filter.OrderID)
		}
		if filter.VisibleToEngineer != nil {
			query = query.Where(`(tasks.engineer_id = ? OR (tasks.engineer_id IS NULL
				AND COALESCE(tasks.external_id, '') = ''
				AND (
					(tasks.order_id IS NULL AND tasks.task_type_id IS NOT NULL)
					OR EXISTS (SELECT 1 FROM orders pool_order WHERE pool_order.id = tasks.order_id
						AND pool_order.status = ? AND COALESCE(pool_order.external_id, '') = '')
				)))`,
				*filter.VisibleToEngineer, domain.OrderStatusFormed)
		}
		if filter.EngineerID != nil {
			query = query.Where("tasks.engineer_id = ?", *filter.EngineerID)
		}
		if filter.Status != nil {
			query = query.Where("tasks.status = ?", *filter.Status)
		}
		if code := strings.TrimSpace(filter.TaskTypeCode); code != "" {
			query = query.Where(
				"EXISTS (SELECT 1 FROM task_types tt WHERE tt.id = tasks.task_type_id AND tt.code = ?)",
				code,
			)
		}
		if filter.HasEquipment {
			query = query.Where("EXISTS (SELECT 1 FROM task_equipment te WHERE te.task_id = tasks.id)")
		}
		if filter.EquipmentID != nil {
			query = query.Where(
				`(EXISTS (
					SELECT 1
					FROM task_equipment te
					JOIN client_equipment ce ON ce.id = te.client_equipment_id
					WHERE te.task_id = tasks.id AND ce.equipment_id = ?
				) OR EXISTS (
					SELECT 1
					FROM task_equipment te
					JOIN equipment eq ON eq.id = ?
					WHERE te.task_id = tasks.id
					  AND te.client_equipment_id IS NULL
					  AND eq.barcode IS NOT NULL
					  AND (
						te.equipment_barcode = eq.barcode
						OR te.equipment_barcode IN (
							SELECT ce2.barcode
							FROM client_equipment ce2
							WHERE ce2.equipment_id = eq.id
						)
					  )
				))`,
				*filter.EquipmentID,
				*filter.EquipmentID,
			)
		}
		if search := strings.TrimSpace(filter.Search); search != "" {
			pattern := "%" + search + "%"
			query = query.Where(
				`(EXISTS (SELECT 1 FROM task_equipment te
				          LEFT JOIN client_equipment ce ON ce.id = te.client_equipment_id
				          LEFT JOIN equipment eq ON eq.id = ce.equipment_id
				          WHERE te.task_id = tasks.id
				            AND (te.equipment_name ILIKE ? OR te.equipment_barcode ILIKE ?
				                 OR ce.barcode ILIKE ? OR eq.barcode ILIKE ?))
				  OR EXISTS (SELECT 1 FROM task_services ts WHERE ts.task_id = tasks.id
				          AND ts.service_name ILIKE ?)
				  OR EXISTS (SELECT 1 FROM task_products tp WHERE tp.task_id = tasks.id
				          AND tp.product_name ILIKE ?)
				  OR EXISTS (SELECT 1 FROM orders o WHERE o.id = tasks.order_id
				          AND o.number ILIKE ?))`,
				pattern, pattern, pattern, pattern, pattern, pattern, pattern,
			)
		}
		return query
	}

	var total int64
	if err := base().Count(&total).Error; err != nil {
		return nil, 0, wrapError("count tasks", err)
	}

	limit, offset := filter.Page.normalize()
	var tasks []domain.Task
	err := r.taskWithDetails(base()).
		Order("tasks.created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&tasks).
		Error
	if err != nil {
		return nil, 0, wrapError("list tasks", err)
	}
	return tasks, total, nil
}

func (r *taskRepository) CountByOrderEquipment(
	ctx context.Context,
	orderID uuid.UUID,
	equipmentID uint64,
) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&domain.TaskEquipment{}).
		Joins("JOIN tasks ON tasks.id = task_equipment.task_id").
		Where("tasks.order_id = ? AND task_equipment.client_equipment_id = ?", orderID, equipmentID).
		Count(&count).
		Error
	if err != nil {
		return 0, wrapError("count tasks for equipment", err)
	}
	return count, nil
}

func (r *taskRepository) CountByOrderEquipmentExcluding(
	ctx context.Context,
	orderID uuid.UUID,
	equipmentID uint64,
	excludeTaskID uuid.UUID,
) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&domain.TaskEquipment{}).
		Joins("JOIN tasks ON tasks.id = task_equipment.task_id").
		Where("tasks.order_id = ? AND task_equipment.client_equipment_id = ? AND tasks.id <> ?",
			orderID, equipmentID, excludeTaskID).
		Count(&count).
		Error
	if err != nil {
		return 0, wrapError("count tasks for equipment", err)
	}
	return count, nil
}

func (r *taskRepository) CountActiveOrdersForEquipment(
	ctx context.Context,
	equipmentID uint64,
	excludeOrderID uuid.UUID,
) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Table("task_equipment").
		Joins("JOIN tasks ON tasks.id = task_equipment.task_id").
		Joins("JOIN orders ON orders.id = tasks.order_id").
		Where("task_equipment.client_equipment_id = ?", equipmentID).
		Where("orders.id <> ?", excludeOrderID).
		Where("orders.status <> ?", domain.OrderStatusCompleted).
		Count(&count).
		Error
	if err != nil {
		return 0, wrapError("count active orders for equipment", err)
	}
	return count, nil
}

func (r *taskRepository) AddServiceHistory(
	ctx context.Context,
	history *domain.TaskServiceHistory,
) error {
	if history.ID == uuid.Nil {
		history.ID = uuid.New()
	}
	return wrapError("add task service history", r.db.WithContext(ctx).Create(history).Error)
}

func (r *taskRepository) UpdateServiceItem(
	ctx context.Context,
	item *domain.TaskServiceItem,
) error {
	return wrapError("update task service", r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Save(item).Error; err != nil {
			return err
		}
		var rawOrderID string
		if err := tx.Model(&domain.Task{}).
			Select("order_id").
			Where("id = ?", item.TaskID).
			Scan(&rawOrderID).Error; err != nil {
			return err
		}
		if rawOrderID != "" {
			orderID, err := uuid.Parse(rawOrderID)
			if err != nil {
				return err
			}
			return recalculateOrderTotal(tx, orderID)
		}
		return nil
	}))
}

func (r *taskRepository) DeleteServiceItem(
	ctx context.Context,
	taskID uuid.UUID,
	serviceItemID uint64,
) error {
	return wrapError("delete task service", r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		result := tx.
			Where("task_id = ? AND id = ?", taskID, serviceItemID).
			Delete(&domain.TaskServiceItem{})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return ErrNotFound
		}
		return recalculateTaskOrderTx(tx, taskID)
	}))
}

func (r *taskRepository) SaveProductItem(
	ctx context.Context,
	item *domain.TaskProductItem,
) error {
	return wrapError("save task product", r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if item.ID == 0 {
			if err := tx.Create(item).Error; err != nil {
				return err
			}
		} else if err := tx.Model(&domain.TaskProductItem{}).
			Where("id = ?", item.ID).
			Updates(map[string]any{
				"product_id":           item.ProductID,
				"task_type_product_id": item.TaskTypeProductID,
				"product_type_id":      item.ProductTypeID,
				"product_name":         item.ProductName,
				"quantity":             item.Quantity,
				"unit_price":           item.UnitPrice,
				"total_price":          item.TotalPrice,
			}).Error; err != nil {
			return err
		}
		var rawOrderID string
		if err := tx.Model(&domain.Task{}).
			Select("order_id").
			Where("id = ?", item.TaskID).
			Scan(&rawOrderID).Error; err != nil {
			return err
		}
		if rawOrderID != "" {
			orderID, err := uuid.Parse(rawOrderID)
			if err != nil {
				return err
			}
			return recalculateOrderTotal(tx, orderID)
		}
		return nil
	}))
}

func (r *taskRepository) DeleteProductItem(
	ctx context.Context,
	taskID uuid.UUID,
	productItemID uint64,
) error {
	return wrapError("delete task product", r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		result := tx.
			Where("task_id = ? AND id = ?", taskID, productItemID).
			Delete(&domain.TaskProductItem{})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return ErrNotFound
		}
		return recalculateTaskOrderTx(tx, taskID)
	}))
}

func recalculateTaskOrderTx(tx *gorm.DB, taskID uuid.UUID) error {
	var rawOrderID string
	if err := tx.Model(&domain.Task{}).
		Select("order_id").
		Where("id = ?", taskID).
		Scan(&rawOrderID).Error; err != nil {
		return err
	}
	if rawOrderID == "" {
		return nil
	}
	orderID, err := uuid.Parse(rawOrderID)
	if err != nil {
		return err
	}
	return recalculateOrderTotal(tx, orderID)
}

func (r *taskRepository) ListServiceHistory(
	ctx context.Context,
	taskID uuid.UUID,
) ([]domain.TaskServiceHistory, error) {
	var items []domain.TaskServiceHistory
	if err := r.db.WithContext(ctx).
		Where("task_id = ?", taskID).
		Order("changed_at DESC").
		Find(&items).
		Error; err != nil {
		return nil, wrapError("list task service history", err)
	}
	return items, nil
}

func (r *taskRepository) AddStatusHistory(
	ctx context.Context,
	history *domain.TaskStatusHistory,
) error {
	if history.ID == uuid.Nil {
		history.ID = uuid.New()
	}
	return wrapError("add task status history", r.db.WithContext(ctx).Create(history).Error)
}

func (r *taskRepository) ListStatusHistory(
	ctx context.Context,
	taskID uuid.UUID,
) ([]domain.TaskStatusHistory, error) {
	var items []domain.TaskStatusHistory
	if err := r.db.WithContext(ctx).
		Where("task_id = ?", taskID).
		Order("changed_at DESC").
		Find(&items).
		Error; err != nil {
		return nil, wrapError("list task status history", err)
	}
	return items, nil
}

func (r *taskRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return wrapError("delete task", r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var task domain.Task
		if err := tx.Select("id", "order_id").First(&task, "id = ?", id).Error; err != nil {
			return err
		}
		if err := tx.Delete(&domain.Task{}, "id = ?", id).Error; err != nil {
			return err
		}
		if task.OrderID != nil {
			return recalculateOrderTotal(tx, *task.OrderID)
		}
		return nil
	}))
}

func (r *taskRepository) taskWithDetails(db *gorm.DB) *gorm.DB {
	return db.
		Joins("LEFT JOIN orders ON orders.id = tasks.order_id").
		Select("tasks.*, COALESCE(orders.status, '') AS order_status, COALESCE(orders.payment_status, '') AS order_payment_status, COALESCE(orders.is_asap, false) AS order_is_asap, COALESCE((SELECT code FROM task_types WHERE task_types.id = tasks.task_type_id), '') AS task_type_code").
		Preload("Engineer").
		Preload("Equipment").
		Preload("Services").
		Preload("Products", func(query *gorm.DB) *gorm.DB {
			return query.Preload("ProductType")
		}).
		Preload("Returns", func(query *gorm.DB) *gorm.DB {
			return query.Order("created_at DESC")
		})
}

func createTaskLinks(tx *gorm.DB, task *domain.Task) error {
	for index := range task.Equipment {
		task.Equipment[index].ID = 0
		task.Equipment[index].TaskID = task.ID
		if err := tx.Create(&task.Equipment[index]).Error; err != nil {
			return err
		}
	}
	for index := range task.Services {
		task.Services[index].ID = 0
		task.Services[index].TaskID = task.ID
		if err := tx.Create(&task.Services[index]).Error; err != nil {
			return err
		}
	}
	for index := range task.Products {
		task.Products[index].ID = 0
		task.Products[index].TaskID = task.ID
		if err := tx.Omit("ProductType").Create(&task.Products[index]).Error; err != nil {
			return err
		}
	}
	return nil
}
