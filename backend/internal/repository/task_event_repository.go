package repository

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"officecom/backend/internal/domain"
)

type taskEventRepository struct {
	db *gorm.DB
}

func newTaskEventRepository(db *gorm.DB) *taskEventRepository {
	return &taskEventRepository{db: db}
}

func (r *taskEventRepository) Create(ctx context.Context, event *domain.TaskEvent) error {
	return wrapError("create task event", r.db.WithContext(ctx).Create(event).Error)
}

func (r *taskEventRepository) ListByTask(
	ctx context.Context,
	taskID uuid.UUID,
) ([]domain.TaskEvent, error) {
	var items []domain.TaskEvent
	if err := r.db.WithContext(ctx).
		Where("task_id = ?", taskID).
		Order("created_at ASC, id ASC").
		Find(&items).
		Error; err != nil {
		return nil, wrapError("list task events", err)
	}
	return items, nil
}
