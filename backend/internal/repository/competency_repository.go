package repository

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"officecom/backend/internal/domain"
)

type competencyRepository struct {
	db *gorm.DB
}

func newCompetencyRepository(db *gorm.DB) *competencyRepository {
	return &competencyRepository{db: db}
}

func (r *competencyRepository) Replace(ctx context.Context, userID uuid.UUID, serviceIDs []uuid.UUID) error {
	serviceIDs = uniqueUUIDs(serviceIDs)

	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var user domain.User
		if err := tx.First(&user, "id = ?", userID).Error; err != nil {
			return wrapError("find engineer for competencies", err)
		}

		services := make([]domain.Service, 0, len(serviceIDs))
		if len(serviceIDs) > 0 {
			if err := tx.Where("id IN ?", serviceIDs).Find(&services).Error; err != nil {
				return wrapError("find services for competencies", err)
			}
			if len(services) != len(serviceIDs) {
				return fmt.Errorf("%w: one or more services do not exist", ErrInvalidReference)
			}
		}

		if err := tx.Model(&user).Association("Competencies").Replace(services); err != nil {
			return wrapError("replace engineer competencies", err)
		}
		return nil
	})
}

func (r *competencyRepository) ListServiceIDs(ctx context.Context, userID uuid.UUID) ([]uuid.UUID, error) {
	var serviceIDs []uuid.UUID
	err := r.db.WithContext(ctx).
		Table("engineer_competencies").
		Where("user_id = ?", userID).
		Pluck("service_id", &serviceIDs).
		Error
	if err != nil {
		return nil, wrapError("list engineer competencies", err)
	}
	return serviceIDs, nil
}

func uniqueUUIDs(ids []uuid.UUID) []uuid.UUID {
	if len(ids) == 0 {
		return nil
	}
	seen := make(map[uuid.UUID]struct{}, len(ids))
	result := make([]uuid.UUID, 0, len(ids))
	for _, id := range ids {
		if _, exists := seen[id]; exists {
			continue
		}
		seen[id] = struct{}{}
		result = append(result, id)
	}
	return result
}
