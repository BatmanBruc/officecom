package repository

import (
	"context"
	"strings"

	"gorm.io/gorm"

	"officecom/backend/internal/domain"
)

type dictionaryRepository struct {
	db *gorm.DB
}

func newDictionaryRepository(db *gorm.DB) *dictionaryRepository {
	return &dictionaryRepository{db: db}
}

func (r *dictionaryRepository) CreateKind(
	ctx context.Context,
	kind *domain.DictionaryKind,
) error {
	return wrapError("create dictionary kind", r.db.WithContext(ctx).Create(kind).Error)
}

func (r *dictionaryRepository) UpdateKind(
	ctx context.Context,
	kind *domain.DictionaryKind,
) error {
	result := r.db.WithContext(ctx).
		Model(&domain.DictionaryKind{}).
		Where("id = ?", kind.ID).
		Updates(map[string]any{
			"name":        kind.Name,
			"description": kind.Description,
			"is_active":   kind.IsActive,
		})
	if result.Error != nil {
		return wrapError("update dictionary kind", result.Error)
	}
	if result.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *dictionaryRepository) FindKindByID(
	ctx context.Context,
	id uint64,
) (*domain.DictionaryKind, error) {
	var kind domain.DictionaryKind
	if err := r.db.WithContext(ctx).First(&kind, id).Error; err != nil {
		return nil, wrapError("find dictionary kind", err)
	}
	return &kind, nil
}

func (r *dictionaryRepository) FindKindBySlug(
	ctx context.Context,
	slug string,
) (*domain.DictionaryKind, error) {
	var kind domain.DictionaryKind
	if err := r.db.WithContext(ctx).
		Where("slug = ?", strings.TrimSpace(slug)).
		First(&kind).Error; err != nil {
		return nil, wrapError("find dictionary kind by slug", err)
	}
	return &kind, nil
}

func (r *dictionaryRepository) ListKinds(ctx context.Context) ([]domain.DictionaryKind, error) {
	var kinds []domain.DictionaryKind
	if err := r.db.WithContext(ctx).
		Order("name ASC, id ASC").
		Find(&kinds).Error; err != nil {
		return nil, wrapError("list dictionary kinds", err)
	}
	return kinds, nil
}

func (r *dictionaryRepository) CreateItem(
	ctx context.Context,
	item *domain.DictionaryItem,
) error {
	return wrapError("create dictionary item", r.db.WithContext(ctx).Create(item).Error)
}

func (r *dictionaryRepository) UpdateItem(
	ctx context.Context,
	item *domain.DictionaryItem,
) error {
	result := r.db.WithContext(ctx).
		Model(&domain.DictionaryItem{}).
		Where("id = ?", item.ID).
		Updates(map[string]any{
			"parent_id":  item.ParentID,
			"value":      item.Value,
			"label":      item.Label,
			"sort_order": item.SortOrder,
			"is_active":  item.IsActive,
			"meta":       item.Meta,
		})
	if result.Error != nil {
		return wrapError("update dictionary item", result.Error)
	}
	if result.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *dictionaryRepository) FindItemByID(
	ctx context.Context,
	id uint64,
) (*domain.DictionaryItem, error) {
	var item domain.DictionaryItem
	if err := r.db.WithContext(ctx).First(&item, id).Error; err != nil {
		return nil, wrapError("find dictionary item", err)
	}
	return &item, nil
}

func (r *dictionaryRepository) FindItemByValue(
	ctx context.Context,
	kindID uint64,
	value string,
) (*domain.DictionaryItem, error) {
	var item domain.DictionaryItem
	if err := r.db.WithContext(ctx).
		Where("kind_id = ? AND value = ?", kindID, strings.TrimSpace(value)).
		First(&item).Error; err != nil {
		return nil, wrapError("find dictionary item by value", err)
	}
	return &item, nil
}

func (r *dictionaryRepository) ListItems(
	ctx context.Context,
	kindID uint64,
) ([]domain.DictionaryItem, error) {
	var items []domain.DictionaryItem
	if err := r.db.WithContext(ctx).
		Where("kind_id = ?", kindID).
		Order("sort_order ASC, label ASC, id ASC").
		Find(&items).Error; err != nil {
		return nil, wrapError("list dictionary items", err)
	}
	return items, nil
}
