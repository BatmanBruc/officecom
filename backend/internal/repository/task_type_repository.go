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
		if err := tx.Omit("Equipment", "ServiceGroups", "Services", "Products").Create(taskType).Error; err != nil {
			return err
		}
		return replaceTaskTypeChildren(tx, taskType)
	}))
}

func (r *taskTypeRepository) Update(ctx context.Context, taskType *domain.TaskType) error {
	return wrapError("update task type", r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Omit("Equipment", "ServiceGroups", "Services", "Products").Save(taskType).Error; err != nil {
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
		Preload("Products.ProductType")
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

type productTypeRepository struct {
	db *gorm.DB
}

func newProductTypeRepository(db *gorm.DB) *productTypeRepository {
	return &productTypeRepository{db: db}
}

func (r *productTypeRepository) List(ctx context.Context) ([]domain.ProductType, error) {
	var types []domain.ProductType
	if err := r.db.WithContext(ctx).Order("name ASC").Find(&types).Error; err != nil {
		return nil, wrapError("list product types", err)
	}
	return types, nil
}

func (r *productTypeRepository) FindByID(ctx context.Context, id uint64) (*domain.ProductType, error) {
	var item domain.ProductType
	if err := r.db.WithContext(ctx).First(&item, id).Error; err != nil {
		return nil, wrapError("find product type", err)
	}
	return &item, nil
}
