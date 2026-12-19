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

func (r *competencyRepository) Replace(ctx context.Context, userID uuid.UUID, taskTypeIDs []uuid.UUID) error {
	taskTypeIDs = uniqueUUIDs(taskTypeIDs)

	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var user domain.User
		if err := tx.First(&user, "id = ?", userID).Error; err != nil {
			return wrapError("find engineer for competencies", err)
		}

		taskTypes := make([]domain.TaskType, 0, len(taskTypeIDs))
		if len(taskTypeIDs) > 0 {
			if err := tx.Where("id IN ?", taskTypeIDs).Find(&taskTypes).Error; err != nil {
				return wrapError("find task types for competencies", err)
			}
			if len(taskTypes) != len(taskTypeIDs) {
				return fmt.Errorf("%w: one or more task types do not exist", ErrInvalidReference)
			}
		}

		if err := tx.Model(&user).Association("Competencies").Replace(taskTypes); err != nil {
			return wrapError("replace engineer competencies", err)
		}
		return nil
	})
}

func (r *competencyRepository) ListTaskTypeIDs(ctx context.Context, userID uuid.UUID) ([]uuid.UUID, error) {
	var taskTypeIDs []uuid.UUID
	err := r.db.WithContext(ctx).
		Table("engineer_task_type_competencies").
		Where("user_id = ?", userID).
		Pluck("task_type_id", &taskTypeIDs).
		Error
	if err != nil {
		return nil, wrapError("list engineer competencies", err)
	}
	return taskTypeIDs, nil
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
