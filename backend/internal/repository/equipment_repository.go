package repository

import (
	"context"
	"strings"

	"gorm.io/gorm"

	"officecom/backend/internal/domain"
)

const dictionaryOptionIDOffset uint64 = 1_000_000_000

type equipmentTypeRepository struct {
	db *gorm.DB
}

func newEquipmentTypeRepository(db *gorm.DB) *equipmentTypeRepository {
	return &equipmentTypeRepository{db: db}
}

func (r *equipmentTypeRepository) CreateType(ctx context.Context, equipmentType *domain.EquipmentType) error {
	return wrapError("create equipment type", r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(equipmentType).Error; err != nil {
			return err
		}
		return tx.Exec(
			`INSERT INTO task_type_products (
				id, task_type_id, product_type_id, quantity, required, sort_order
			)
			SELECT gen_random_uuid(), tt.id, ?, 1, false, ?
			FROM task_types tt
			ON CONFLICT (task_type_id, product_type_id) DO NOTHING`,
			equipmentType.ID, equipmentType.ID,
		).Error
	}))
}

func (r *equipmentTypeRepository) ListTypes(ctx context.Context) ([]domain.EquipmentType, error) {
	var types []domain.EquipmentType
	err := r.db.WithContext(ctx).
		Preload("Fields", func(query *gorm.DB) *gorm.DB {
			return query.Order("sort_order ASC, id ASC").Preload("Options", func(options *gorm.DB) *gorm.DB {
				return options.Order("sort_order ASC, id ASC")
			})
		}).
		Order("name ASC").
		Find(&types).
		Error
	if err != nil {
		return nil, wrapError("list equipment types", err)
	}
	for index := range types {
		if err := r.enrichDictionaryOptions(ctx, types[index].Fields); err != nil {
			return nil, err
		}
	}
	return types, nil
}

func (r *equipmentTypeRepository) UpdateType(
	ctx context.Context,
	equipmentType *domain.EquipmentType,
) error {
	result := r.db.WithContext(ctx).
		Model(&domain.EquipmentType{}).
		Where("id = ?", equipmentType.ID).
		Updates(map[string]any{
			"name":        equipmentType.Name,
			"description": equipmentType.Description,
			"external_id": equipmentType.ExternalID,
		})
	if result.Error != nil {
		return wrapError("update equipment type", result.Error)
	}
	if result.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *equipmentTypeRepository) FindTypeByID(ctx context.Context, id uint64) (*domain.EquipmentType, error) {
	var equipmentType domain.EquipmentType
	err := r.db.WithContext(ctx).
		Preload("Fields", func(query *gorm.DB) *gorm.DB {
			return query.Order("sort_order ASC, id ASC").Preload("Options", func(options *gorm.DB) *gorm.DB {
				return options.Order("sort_order ASC, id ASC")
			})
		}).
		First(&equipmentType, id).
		Error
	if err != nil {
		return nil, wrapError("find equipment type", err)
	}
	if err := r.enrichDictionaryOptions(ctx, equipmentType.Fields); err != nil {
		return nil, err
	}
	return &equipmentType, nil
}

func (r *equipmentTypeRepository) FindTypeByCode(ctx context.Context, code string) (*domain.EquipmentType, error) {
	var equipmentType domain.EquipmentType
	err := r.db.WithContext(ctx).
		Where("code = ?", strings.TrimSpace(code)).
		First(&equipmentType).
		Error
	if err != nil {
		return nil, wrapError("find equipment type by code", err)
	}
	return &equipmentType, nil
}

func (r *equipmentTypeRepository) CreateField(ctx context.Context, field *domain.EquipmentTypeField) error {
	return wrapError("create equipment field", r.db.WithContext(ctx).Create(field).Error)
}

func (r *equipmentTypeRepository) FindFieldByID(ctx context.Context, id uint64) (*domain.EquipmentTypeField, error) {
	var field domain.EquipmentTypeField
	err := r.db.WithContext(ctx).
		Preload("Options", func(options *gorm.DB) *gorm.DB {
			return options.Order("sort_order ASC, id ASC")
		}).
		First(&field, id).
		Error
	if err != nil {
		return nil, wrapError("find equipment field", err)
	}
	fields := []domain.EquipmentTypeField{field}
	if err := r.enrichDictionaryOptions(ctx, fields); err != nil {
		return nil, err
	}
	return &fields[0], nil
}

func (r *equipmentTypeRepository) enrichDictionaryOptions(
	ctx context.Context,
	fields []domain.EquipmentTypeField,
) error {
	slugs := make([]string, 0)
	seenSlugs := make(map[string]bool)
	for _, field := range fields {
		slug := strings.TrimSpace(field.OptionsKind)
		if slug == "" || seenSlugs[slug] {
			continue
		}
		seenSlugs[slug] = true
		slugs = append(slugs, slug)
	}
	if len(slugs) == 0 {
		return nil
	}

	var kinds []domain.DictionaryKind
	if err := r.db.WithContext(ctx).Where("slug IN ?", slugs).Find(&kinds).Error; err != nil {
		return wrapError("find dictionary kinds for equipment fields", err)
	}
	if len(kinds) == 0 {
		return nil
	}
	kindIDs := make([]uint64, 0, len(kinds))
	kindIDBySlug := make(map[string]uint64, len(kinds))
	for _, kind := range kinds {
		kindIDs = append(kindIDs, kind.ID)
		kindIDBySlug[kind.Slug] = kind.ID
	}

	var items []domain.DictionaryItem
	if err := r.db.WithContext(ctx).
		Where("kind_id IN ?", kindIDs).
		Order("sort_order ASC, label ASC, id ASC").
		Find(&items).Error; err != nil {
		return wrapError("find dictionary items for equipment fields", err)
	}
	itemsByKind := make(map[uint64][]domain.DictionaryItem, len(kinds))
	for _, item := range items {
		itemsByKind[item.KindID] = append(itemsByKind[item.KindID], item)
	}

	for index := range fields {
		slug := strings.TrimSpace(fields[index].OptionsKind)
		if slug == "" {
			continue
		}
		kindID, ok := kindIDBySlug[slug]
		if !ok {
			fields[index].Options = []domain.EquipmentFieldOption{}
			continue
		}
		options := make([]domain.EquipmentFieldOption, 0, len(itemsByKind[kindID]))
		for _, item := range itemsByKind[kindID] {
			var parentID *uint64
			if item.ParentID != nil {
				value := *item.ParentID + dictionaryOptionIDOffset
				parentID = &value
			}
			options = append(options, domain.EquipmentFieldOption{
				ID:        item.ID + dictionaryOptionIDOffset,
				FieldID:   fields[index].ID,
				ParentID:  parentID,
				Value:     item.Value,
				Label:     item.Label,
				SortOrder: item.SortOrder,
				IsActive:  item.IsActive,
				Meta:      item.Meta,
				CreatedAt: item.CreatedAt,
			})
		}
		fields[index].Options = options
	}
	return nil
}

func (r *equipmentTypeRepository) SetFieldActive(ctx context.Context, id uint64, active bool) error {
	result := r.db.WithContext(ctx).
		Model(&domain.EquipmentTypeField{}).
		Where("id = ?", id).
		Update("is_active", active)
	if result.Error != nil {
		return wrapError("set equipment field active", result.Error)
	}
	if result.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *equipmentTypeRepository) UpdateField(
	ctx context.Context,
	field *domain.EquipmentTypeField,
) error {
	result := r.db.WithContext(ctx).
		Model(&domain.EquipmentTypeField{}).
		Where("id = ?", field.ID).
		Updates(map[string]any{
			"scope":        field.Scope,
			"options_kind": field.OptionsKind,
			"is_active":    field.IsActive,
		})
	if result.Error != nil {
		return wrapError("update equipment field", result.Error)
	}
	if result.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *equipmentTypeRepository) DeleteField(ctx context.Context, id uint64) error {
	return wrapError("delete equipment field", r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var field domain.EquipmentTypeField
		if err := tx.First(&field, id).Error; err != nil {
			return err
		}
		if err := tx.Exec(
			`UPDATE equipment_field_options
			 SET parent_id = NULL
			 WHERE field_id <> ?
			   AND parent_id IN (
			       SELECT id FROM equipment_field_options WHERE field_id = ?
			   )`,
			id, id,
		).Error; err != nil {
			return err
		}
		if err := tx.Model(&domain.EquipmentTypeField{}).
			Where("depends_on_field_id = ?", id).
			Update("depends_on_field_id", nil).Error; err != nil {
			return err
		}
		if err := tx.Where("field_id = ?", id).
			Delete(&domain.EquipmentFieldOption{}).Error; err != nil {
			return err
		}
		result := tx.Delete(&domain.EquipmentTypeField{}, id)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return ErrNotFound
		}
		return nil
	}))
}

func (r *equipmentTypeRepository) CreateOption(ctx context.Context, option *domain.EquipmentFieldOption) error {
	return wrapError("create equipment option", r.db.WithContext(ctx).Create(option).Error)
}

func (r *equipmentTypeRepository) FindOptionByID(ctx context.Context, id uint64) (*domain.EquipmentFieldOption, error) {
	var option domain.EquipmentFieldOption
	if err := r.db.WithContext(ctx).First(&option, id).Error; err != nil {
		return nil, wrapError("find equipment option", err)
	}
	return &option, nil
}

func (r *equipmentTypeRepository) ListOptions(
	ctx context.Context,
	fieldID uint64,
	activeOnly bool,
) ([]domain.EquipmentFieldOption, error) {
	var options []domain.EquipmentFieldOption
	query := r.db.WithContext(ctx).
		Where("field_id = ?", fieldID)
	if activeOnly {
		query = query.Where("is_active = ?", true)
	}
	if err := query.Order("sort_order ASC, id ASC").Find(&options).Error; err != nil {
		return nil, wrapError("list equipment options", err)
	}
	return options, nil
}

type equipmentRepository struct {
	db *gorm.DB
}

func newEquipmentRepository(db *gorm.DB) *equipmentRepository {
	return &equipmentRepository{db: db}
}

func (r *equipmentRepository) Create(ctx context.Context, equipment *domain.Equipment) error {
	return wrapError("create equipment", r.db.WithContext(ctx).Omit("Type").Create(equipment).Error)
}

func (r *equipmentRepository) Update(ctx context.Context, equipment *domain.Equipment) error {
	return wrapError("update equipment", r.db.WithContext(ctx).Omit("Type").Save(equipment).Error)
}

func (r *equipmentRepository) FindByID(ctx context.Context, id uint64) (*domain.Equipment, error) {
	var equipment domain.Equipment
	err := r.db.WithContext(ctx).Preload("Type").First(&equipment, id).Error
	if err != nil {
		return nil, wrapError("find equipment", err)
	}
	return &equipment, nil
}

func (r *equipmentRepository) FindByBarcode(
	ctx context.Context,
	barcode string,
) (*domain.Equipment, error) {
	var item domain.Equipment
	if err := r.db.WithContext(ctx).
		Where("barcode = ?", strings.TrimSpace(barcode)).
		First(&item).
		Error; err != nil {
		return nil, wrapError("find equipment by barcode", err)
	}
	return &item, nil
}

func (r *equipmentRepository) List(
	ctx context.Context,
	filter EquipmentFilter,
) ([]domain.Equipment, int64, error) {
	base := func() *gorm.DB {
		query := r.db.WithContext(ctx).Model(&domain.Equipment{})
		if filter.TypeID != nil {
			query = query.Where("equipment.type_id = ?", *filter.TypeID)
		}
		if search := strings.TrimSpace(filter.Search); search != "" {
			pattern := "%" + search + "%"
			query = query.
				Joins("JOIN equipment_types ON equipment_types.id = equipment.type_id").
				Where(
					"(equipment.barcode ILIKE ? OR equipment_types.name ILIKE ? OR equipment_types.code ILIKE ?)",
					pattern, pattern, pattern,
				)
		}
		return query
	}

	var total int64
	if err := base().Count(&total).Error; err != nil {
		return nil, 0, wrapError("count equipment", err)
	}

	limit, offset := filter.Page.normalize()
	var items []domain.Equipment
	if err := base().
		Preload("Type").
		Order("equipment.created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&items).
		Error; err != nil {
		return nil, 0, wrapError("list equipment", err)
	}
	return items, total, nil
}
