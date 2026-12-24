package repository

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"officecom/backend/internal/domain"
)

type serviceRepository struct {
	db *gorm.DB
}

func newServiceRepository(db *gorm.DB) *serviceRepository {
	return &serviceRepository{db: db}
}

func (r *serviceRepository) Create(ctx context.Context, service *domain.Service) error {
	return wrapError("create service", r.db.WithContext(ctx).Create(service).Error)
}

func (r *serviceRepository) Update(ctx context.Context, service *domain.Service) error {
	return wrapError("update service", r.db.WithContext(ctx).Save(service).Error)
}

func (r *serviceRepository) FindByID(ctx context.Context, id uuid.UUID) (*domain.Service, error) {
	var service domain.Service
	err := r.db.WithContext(ctx).First(&service, "id = ?", id).Error
	if err != nil {
		return nil, wrapError("find service by id", err)
	}
	return &service, nil
}

func (r *serviceRepository) FindBySlug(ctx context.Context, slug string) (*domain.Service, error) {
	var service domain.Service
	err := r.db.WithContext(ctx).
		Where("slug = ?", strings.TrimSpace(slug)).
		First(&service).
		Error
	if err != nil {
		return nil, wrapError("find service by slug", err)
	}
	return &service, nil
}

func (r *serviceRepository) List(ctx context.Context, filter ServiceFilter) ([]domain.Service, int64, error) {
	base := func() *gorm.DB {
		query := r.db.WithContext(ctx).Model(&domain.Service{})
		if filter.IsActive != nil {
			query = query.Where("is_active = ?", *filter.IsActive)
		} else if filter.ActiveOnly {
			query = query.Where("is_active = ?", true)
		}
		if search := strings.TrimSpace(filter.Search); search != "" {
			pattern := "%" + search + "%"
			query = query.Where(
				"(name ILIKE ? OR description ILIKE ? OR external_id ILIKE ?)",
				pattern, pattern, pattern,
			)
		}
		return query
	}

	var total int64
	if err := base().Count(&total).Error; err != nil {
		return nil, 0, wrapError("count services", err)
	}

	limit, offset := filter.Page.normalize()
	var services []domain.Service
	err := base().
		Order("sort_order ASC, name ASC").
		Limit(limit).
		Offset(offset).
		Find(&services).
		Error
	if err != nil {
		return nil, 0, wrapError("list services", err)
	}
	return services, total, nil
}
