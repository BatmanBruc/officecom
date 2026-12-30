package repository

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"officecom/backend/internal/domain"
)

type taskTypeRepository struct {
	db *gorm.DB
}

func newTaskTypeRepository(db *gorm.DB) *taskTypeRepository {
	return &taskTypeRepository{db: db}
}

func (r *taskTypeRepository) Create(ctx context.Context, taskType *domain.TaskType) error {
	return wrapError("create task type", r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Omit("Equipment", "ServiceGroups", "Services", "Products", "Fields").Create(taskType).Error; err != nil {
			return err
		}
		return replaceTaskTypeChildren(tx, taskType)
	}))
}

func (r *taskTypeRepository) Update(ctx context.Context, taskType *domain.TaskType) error {
	return wrapError("update task type", r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Omit("Equipment", "ServiceGroups", "Services", "Products", "Fields").Save(taskType).Error; err != nil {
			return err
		}
		if err := tx.Where("task_type_id = ?", taskType.ID).Delete(&domain.TaskTypeEquipment{}).Error; err != nil {
			return err
		}
		if err := tx.Where("task_type_id = ?", taskType.ID).Delete(&domain.TaskTypeService{}).Error; err != nil {
			return err
		}
		if err := tx.Where("task_type_id = ?", taskType.ID).Delete(&domain.TaskTypeServiceGroup{}).Error; err != nil {
			return err
		}
		if err := tx.Where("task_type_id = ?", taskType.ID).Delete(&domain.TaskTypeProduct{}).Error; err != nil {
			return err
		}
		return replaceTaskTypeChildren(tx, taskType)
	}))
}

func (r *taskTypeRepository) UpdateMeta(ctx context.Context, taskType *domain.TaskType) error {
	result := r.db.WithContext(ctx).
		Model(&domain.TaskType{}).
		Where("id = ?", taskType.ID).
		Updates(map[string]any{
			"code":        taskType.Code,
			"name":        taskType.Name,
			"description": taskType.Description,
			"is_active":   taskType.IsActive,
		})
	if result.Error != nil {
		return wrapError("update task type meta", result.Error)
	}
	if result.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *taskTypeRepository) FindByID(ctx context.Context, id uuid.UUID) (*domain.TaskType, error) {
	var taskType domain.TaskType
	err := r.taskTypeWithDetails(r.db.WithContext(ctx)).First(&taskType, "id = ?", id).Error
	if err != nil {
		return nil, wrapError("find task type", err)
	}
	return &taskType, nil
}

func (r *taskTypeRepository) List(ctx context.Context, activeOnly bool) ([]domain.TaskType, error) {
	var types []domain.TaskType
	query := r.taskTypeWithDetails(r.db.WithContext(ctx))
	if activeOnly {
		query = query.Where("task_types.is_active = ?", true)
	}
	if err := query.Order("task_types.name ASC").Find(&types).Error; err != nil {
		return nil, wrapError("list task types", err)
	}
	return types, nil
}

func (r *taskTypeRepository) taskTypeWithDetails(db *gorm.DB) *gorm.DB {
	return db.
		Preload("Equipment", func(q *gorm.DB) *gorm.DB { return q.Order("sort_order ASC") }).
		Preload("Equipment.EquipmentType").
		Preload("ServiceGroups", func(q *gorm.DB) *gorm.DB { return q.Order("sort_order ASC") }).
		Preload("Services", func(q *gorm.DB) *gorm.DB { return q.Order("sort_order ASC") }).
		Preload("Services.Service").
		Preload("Products", func(q *gorm.DB) *gorm.DB { return q.Order("sort_order ASC") }).
		Preload("Products.ProductType").
		Preload("Products.Product").
		Preload("Products.Product.ProductType").
		Preload("Fields", func(q *gorm.DB) *gorm.DB {
			return q.Order("sort_order ASC, created_at ASC")
		}).
		Preload("Fields.Options", func(q *gorm.DB) *gorm.DB {
			return q.Order("sort_order ASC, created_at ASC")
		})
}

func (r *taskTypeRepository) CreateField(ctx context.Context, field *domain.TaskTypeField) error {
	return wrapError("create task type field", r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		options := field.Options
		field.Options = nil
		if err := tx.Create(field).Error; err != nil {
			return err
		}
		for index := range options {
			options[index].FieldID = field.ID
			if options[index].ID == uuid.Nil {
				options[index].ID = uuid.New()
			}
			if err := tx.Create(&options[index]).Error; err != nil {
				return err
			}
		}
		field.Options = options
		return nil
	}))
}

func (r *taskTypeRepository) SetFieldActive(
	ctx context.Context,
	taskTypeID, fieldID uuid.UUID,
	active bool,
) error {
	result := r.db.WithContext(ctx).
		Model(&domain.TaskTypeField{}).
		Where("id = ? AND task_type_id = ?", fieldID, taskTypeID).
		Update("is_active", active)
	if result.Error != nil {
		return wrapError("set task type field active", result.Error)
	}
	if result.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *taskTypeRepository) CreateOption(
	ctx context.Context,
	option *domain.TaskTypeFieldOption,
) error {
	return wrapError("create task type field option", r.db.WithContext(ctx).Create(option).Error)
}

func (r *taskTypeRepository) CreateServiceGroup(
	ctx context.Context,
	group *domain.TaskTypeServiceGroup,
) error {
	if group.ID == uuid.Nil {
		group.ID = uuid.New()
	}
	return wrapError(
		"create task type service group",
		r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			// GORM подставляет DB-default для нулевого MinSelect; сохраняем
			// переданное значение, в том числе 0 (необязательная группа).
			if err := tx.Omit("MinSelect").Create(group).Error; err != nil {
				return err
			}
			return tx.Model(group).Update("min_select", group.MinSelect).Error
		}),
	)
}

func (r *taskTypeRepository) CreateEquipment(
	ctx context.Context,
	equipment *domain.TaskTypeEquipment,
) error {
	if equipment.ID == uuid.Nil {
		equipment.ID = uuid.New()
	}
	return wrapError(
		"create task type equipment",
		r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			if err := tx.Omit("MinQuantity").Create(equipment).Error; err != nil {
				return err
			}
			return tx.Model(equipment).Update("min_quantity", equipment.MinQuantity).Error
		}),
	)
}

func (r *taskTypeRepository) DeleteEquipment(
	ctx context.Context,
	id uuid.UUID,
) error {
	result := r.db.WithContext(ctx).Delete(&domain.TaskTypeEquipment{}, "id = ?", id)
	if result.Error != nil {
		return wrapError("delete task type equipment", result.Error)
	}
	if result.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *taskTypeRepository) CreateService(
	ctx context.Context,
	service *domain.TaskTypeService,
) error {
	if service.ID == uuid.Nil {
		service.ID = uuid.New()
	}
	return wrapError("create task type service", r.db.WithContext(ctx).Create(service).Error)
}

func (r *taskTypeRepository) DeleteService(ctx context.Context, id uuid.UUID) error {
	result := r.db.WithContext(ctx).Delete(&domain.TaskTypeService{}, "id = ?", id)
	if result.Error != nil {
		return wrapError("delete task type service", result.Error)
	}
	if result.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *taskTypeRepository) CreateProduct(
	ctx context.Context,
	product *domain.TaskTypeProduct,
) error {
	if product.ID == uuid.Nil {
		product.ID = uuid.New()
	}
	return wrapError("create task type product", r.db.WithContext(ctx).Create(product).Error)
}

func (r *taskTypeRepository) DeleteProduct(ctx context.Context, id uuid.UUID) error {
	result := r.db.WithContext(ctx).Delete(&domain.TaskTypeProduct{}, "id = ?", id)
	if result.Error != nil {
		return wrapError("delete task type product", result.Error)
	}
	if result.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *taskTypeRepository) CountTasks(
	ctx context.Context,
	taskTypeID uuid.UUID,
) (int64, error) {
	var count int64
	if err := r.db.WithContext(ctx).
		Model(&domain.Task{}).
		Where("task_type_id = ?", taskTypeID).
		Count(&count).Error; err != nil {
		return 0, wrapError("count tasks by task type", err)
	}
	return count, nil
}

func (r *taskTypeRepository) Delete(ctx context.Context, id uuid.UUID) error {
	result := r.db.WithContext(ctx).Delete(&domain.TaskType{}, "id = ?", id)
	if result.Error != nil {
		return wrapError("delete task type", result.Error)
	}
	if result.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func replaceTaskTypeChildren(tx *gorm.DB, taskType *domain.TaskType) error {
	for index := range taskType.Equipment {
		if taskType.Equipment[index].ID == uuid.Nil {
			taskType.Equipment[index].ID = uuid.New()
		}
		taskType.Equipment[index].TaskTypeID = taskType.ID
		if err := tx.Create(&taskType.Equipment[index]).Error; err != nil {
			return err
		}
	}
	for index := range taskType.ServiceGroups {
		if taskType.ServiceGroups[index].ID == uuid.Nil {
			taskType.ServiceGroups[index].ID = uuid.New()
		}
		taskType.ServiceGroups[index].TaskTypeID = taskType.ID
		if err := tx.Create(&taskType.ServiceGroups[index]).Error; err != nil {
			return err
		}
	}
	for index := range taskType.Services {
		if taskType.Services[index].ID == uuid.Nil {
			taskType.Services[index].ID = uuid.New()
		}
		taskType.Services[index].TaskTypeID = taskType.ID
		if err := tx.Create(&taskType.Services[index]).Error; err != nil {
			return err
		}
	}
	for index := range taskType.Products {
		if taskType.Products[index].ID == uuid.Nil {
			taskType.Products[index].ID = uuid.New()
		}
		taskType.Products[index].TaskTypeID = taskType.ID
		if err := tx.Create(&taskType.Products[index]).Error; err != nil {
			return err
		}
	}
	return nil
}
