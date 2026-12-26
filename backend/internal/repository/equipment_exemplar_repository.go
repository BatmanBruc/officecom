package repository

import (
	"context"
	"strings"

	"gorm.io/gorm"

	"officecom/backend/internal/domain"
)

type equipmentExemplarRepository struct {
	db *gorm.DB
}

func newEquipmentExemplarRepository(db *gorm.DB) EquipmentExemplarRepository {
	return &equipmentExemplarRepository{db: db}
}

func (r *equipmentExemplarRepository) List(
	ctx context.Context,
	filter EquipmentExemplarFilter,
) ([]domain.EquipmentExemplar, error) {
	query := r.db.WithContext(ctx).Model(&domain.EquipmentExemplar{})
	if filter.TypeID != nil {
		query = query.Where("type_id = ?", *filter.TypeID)
	}
	if search := strings.TrimSpace(filter.Search); search != "" {
		query = query.Where("name ILIKE ?", "%"+search+"%")
	}
	limit := filter.Limit
	if limit <= 0 {
		limit = 50
	}
	if limit > 100 {
		limit = 100
	}
	var items []domain.EquipmentExemplar
	if err := query.Order("name ASC, id ASC").Limit(limit).Find(&items).Error; err != nil {
		return nil, wrapError("list equipment exemplars", err)
	}
	return items, nil
}

func (r *equipmentExemplarRepository) Create(
	ctx context.Context,
	exemplar *domain.EquipmentExemplar,
) error {
	return wrapError("create equipment exemplar", r.db.WithContext(ctx).Create(exemplar).Error)
}

func (r *equipmentExemplarRepository) FindByID(
	ctx context.Context,
	id uint64,
) (*domain.EquipmentExemplar, error) {
	var item domain.EquipmentExemplar
	if err := r.db.WithContext(ctx).First(&item, id).Error; err != nil {
		return nil, wrapError("find equipment exemplar", err)
	}
	return &item, nil
}

func (r *equipmentExemplarRepository) Update(
	ctx context.Context,
	exemplar *domain.EquipmentExemplar,
) error {
	return wrapError("update equipment exemplar", r.db.WithContext(ctx).Save(exemplar).Error)
}

func (r *equipmentExemplarRepository) Delete(ctx context.Context, id uint64) error {
	return wrapError(
		"delete equipment exemplar",
		r.db.WithContext(ctx).Delete(&domain.EquipmentExemplar{}, id).Error,
	)
}
