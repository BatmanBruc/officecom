package repository

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"officecom/backend/internal/domain"
)

type userRepository struct {
	db *gorm.DB
}

func newUserRepository(db *gorm.DB) *userRepository {
	return &userRepository{db: db}
}

func (r *userRepository) Create(ctx context.Context, user *domain.User) error {
	return wrapError("create user", r.db.WithContext(ctx).Create(user).Error)
}

func (r *userRepository) Update(ctx context.Context, user *domain.User) error {
	return wrapError("update user", r.db.WithContext(ctx).Save(user).Error)
}

func (r *userRepository) FindByID(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	var user domain.User
	err := r.db.WithContext(ctx).
		Preload("Competencies").
		First(&user, "id = ?", id).
		Error
	if err != nil {
		return nil, wrapError("find user by id", err)
	}
	return &user, nil
}

func (r *userRepository) FindByEmail(ctx context.Context, email string) (*domain.User, error) {
	var user domain.User
	err := r.db.WithContext(ctx).
		Where("email = ?", strings.TrimSpace(email)).
		First(&user).
		Error
	if err != nil {
		return nil, wrapError("find user by email", err)
	}
	return &user, nil
}

func (r *userRepository) List(ctx context.Context, filter UserFilter) ([]domain.User, int64, error) {
	base := func() *gorm.DB {
		query := r.db.WithContext(ctx).Model(&domain.User{})

		if filter.Role != nil {
			query = query.Where("role = ?", *filter.Role)
		}
		if filter.ExcludeAdmins {
			query = query.Where("role <> ?", domain.RoleAdmin)
		}
		if filter.TaskTypeID != nil {
			query = query.Joins(
				"JOIN engineer_task_type_competencies ON engineer_task_type_competencies.user_id = users.id AND engineer_task_type_competencies.task_type_id = ?",
				*filter.TaskTypeID,
			)
		}
		if filter.IsActive != nil {
			query = query.Where("is_active = ?", *filter.IsActive)
		}
		if search := strings.TrimSpace(filter.Search); search != "" {
			pattern := "%" + search + "%"
			query = query.Where(
				"(last_name ILIKE ? OR first_name ILIKE ? OR middle_name ILIKE ? OR organization_name ILIKE ? OR email ILIKE ? OR phone ILIKE ?)",
				pattern, pattern, pattern, pattern, pattern, pattern,
			)
		}
		return query
	}

	var total int64
	if err := base().Count(&total).Error; err != nil {
		return nil, 0, wrapError("count users", err)
	}

	limit, offset := filter.Page.normalize()
	var users []domain.User
	query := base()
	if filter.PreloadCompetencies {
		query = query.Preload("Competencies")
	}
	err := query.
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&users).
		Error
	if err != nil {
		return nil, 0, wrapError("list users", err)
	}
	return users, total, nil
}
