package repository

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"officecom/backend/internal/domain"
)

type actionRepository struct {
	db *gorm.DB
}

func newActionRepository(db *gorm.DB) *actionRepository {
	return &actionRepository{db: db}
}

func (r *actionRepository) Create(ctx context.Context, action *domain.Action) error {
	return wrapError("create action", r.db.WithContext(ctx).Create(action).Error)
}

func (r *actionRepository) Update(ctx context.Context, action *domain.Action) error {
	return wrapError("update action", r.db.WithContext(ctx).Save(action).Error)
}

func (r *actionRepository) FindByID(ctx context.Context, id uuid.UUID) (*domain.Action, error) {
	var action domain.Action
	if err := r.db.WithContext(ctx).First(&action, "id = ?", id).Error; err != nil {
		return nil, wrapError("find action by id", err)
	}
	return &action, nil
}

func (r *actionRepository) FindByBarcode(ctx context.Context, barcode string) (*domain.Action, error) {
	var action domain.Action
	err := r.db.WithContext(ctx).
		Where("barcode = ?", strings.TrimSpace(barcode)).
		First(&action).
		Error
	if err != nil {
		return nil, wrapError("find action by barcode", err)
	}
	return &action, nil
}

func (r *actionRepository) List(
	ctx context.Context,
	filter ActionFilter,
) ([]domain.Action, int64, error) {
	base := func() *gorm.DB {
		query := r.db.WithContext(ctx).Model(&domain.Action{})
		if search := strings.TrimSpace(filter.Search); search != "" {
			pattern := "%" + search + "%"
			query = query.Where("(name ILIKE ? OR barcode ILIKE ?)", pattern, pattern)
		}
		return query
	}

	var total int64
	if err := base().Count(&total).Error; err != nil {
		return nil, 0, wrapError("count actions", err)
	}

	limit, offset := filter.Page.normalize()
	var actions []domain.Action
	if err := base().
		Order("name ASC, barcode ASC").
		Limit(limit).
		Offset(offset).
		Find(&actions).
		Error; err != nil {
		return nil, 0, wrapError("list actions", err)
	}
	return actions, total, nil
}

func (r *actionRepository) Delete(ctx context.Context, id uuid.UUID) error {
	result := r.db.WithContext(ctx).Delete(&domain.Action{}, "id = ?", id)
	if result.Error != nil {
		return wrapError("delete action", result.Error)
	}
	if result.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}
