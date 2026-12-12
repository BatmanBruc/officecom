package repository

import (
	"context"
	"strings"

	"gorm.io/gorm"

	"officecom/backend/internal/domain"
)

type clientEquipmentRepository struct {
	db *gorm.DB
}

func newClientEquipmentRepository(db *gorm.DB) *clientEquipmentRepository {
	return &clientEquipmentRepository{db: db}
}

func (r *clientEquipmentRepository) Create(ctx context.Context, item *domain.ClientEquipment) error {
	return wrapError(
		"create client equipment",
		r.db.WithContext(ctx).Omit("Equipment", "Client").Create(item).Error,
	)
}

func (r *clientEquipmentRepository) FindByID(
	ctx context.Context,
	id uint64,
) (*domain.ClientEquipment, error) {
	var item domain.ClientEquipment
	err := r.db.WithContext(ctx).
		Preload("Equipment").
		Preload("Client").
		First(&item, id).
		Error
	if err != nil {
		return nil, wrapError("find client equipment", err)
	}
	return &item, nil
}

func (r *clientEquipmentRepository) Update(
	ctx context.Context,
	item *domain.ClientEquipment,
) error {
	return wrapError("update client equipment", r.db.WithContext(ctx).
		Omit("Equipment", "Client").
		Save(item).
		Error)
}

func (r *clientEquipmentRepository) FindByBarcode(
	ctx context.Context,
	barcode string,
) (*domain.ClientEquipment, error) {
	var item domain.ClientEquipment
	if err := r.db.WithContext(ctx).
		Where("barcode = ?", strings.TrimSpace(barcode)).
		First(&item).
		Error; err != nil {
		return nil, wrapError("find client equipment by barcode", err)
	}
	return &item, nil
}

func (r *clientEquipmentRepository) List(
	ctx context.Context,
	filter ClientEquipmentFilter,
) ([]domain.ClientEquipment, int64, error) {
	base := func() *gorm.DB {
		query := r.db.WithContext(ctx).
			Model(&domain.ClientEquipment{}).
			Joins("JOIN equipment ON equipment.id = client_equipment.equipment_id").
			Joins("JOIN users ON users.id = client_equipment.client_id")
		if filter.ClientID != nil {
			query = query.Where("client_equipment.client_id = ?", *filter.ClientID)
		}
		if filter.EquipmentID != nil {
			query = query.Where("client_equipment.equipment_id = ?", *filter.EquipmentID)
		}
		if search := strings.TrimSpace(filter.Search); search != "" {
			pattern := "%" + search + "%"
			query = query.Where(
				`(client_equipment.barcode ILIKE ? OR equipment.barcode ILIKE ? OR
				  users.last_name ILIKE ? OR users.first_name ILIKE ? OR users.email ILIKE ? OR
				  client_equipment.client_name ILIKE ? OR client_equipment.client_phone ILIKE ?)`,
				pattern, pattern, pattern, pattern, pattern, pattern, pattern,
			)
		}
		return query
	}

	var total int64
	if err := base().Count(&total).Error; err != nil {
		return nil, 0, wrapError("count client equipment", err)
	}

	limit, offset := filter.Page.normalize()
	var items []domain.ClientEquipment
	if err := base().
		Preload("Equipment").
		Preload("Client").
		Order("client_equipment.created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&items).
		Error; err != nil {
		return nil, 0, wrapError("list client equipment", err)
	}
	return items, total, nil
}

func (r *clientEquipmentRepository) Delete(ctx context.Context, id uint64) error {
	result := r.db.WithContext(ctx).Delete(&domain.ClientEquipment{}, id)
	if result.Error != nil {
		return wrapError("delete client equipment", result.Error)
	}
	if result.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}
