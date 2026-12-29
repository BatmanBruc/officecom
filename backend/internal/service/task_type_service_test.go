package service

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"officecom/backend/internal/domain"
	"officecom/backend/internal/repository"
)

type taskTypeRepoStub struct {
	repository.TaskTypeRepository
	item    *domain.TaskType
	count   int64
	deleted bool
}

func (r *taskTypeRepoStub) FindByID(
	context.Context,
	uuid.UUID,
) (*domain.TaskType, error) {
	if r.item == nil {
		return nil, repository.ErrNotFound
	}
	return r.item, nil
}

func (r *taskTypeRepoStub) CountTasks(context.Context, uuid.UUID) (int64, error) {
	return r.count, nil
}

func (r *taskTypeRepoStub) Delete(context.Context, uuid.UUID) error {
	r.deleted = true
	return nil
}

func TestDeleteTaskType(t *testing.T) {
	t.Run("rejects system type", func(t *testing.T) {
		repo := &taskTypeRepoStub{
			item: &domain.TaskType{ID: uuid.New(), Code: "ordinary"},
		}
		service := &TaskTypeManagement{types: repo}
		err := service.Delete(context.Background(), domain.RoleAdmin, repo.item.ID)
		if !errors.Is(err, ErrConflict) {
			t.Fatalf("error = %v, want conflict", err)
		}
		if repo.deleted {
			t.Fatal("system type was deleted")
		}
	})

	t.Run("rejects type with tasks", func(t *testing.T) {
		repo := &taskTypeRepoStub{
			item:  &domain.TaskType{ID: uuid.New(), Code: "custom_type"},
			count: 1,
		}
		service := &TaskTypeManagement{types: repo}
		err := service.Delete(context.Background(), domain.RoleAdmin, repo.item.ID)
		if !errors.Is(err, ErrConflict) {
			t.Fatalf("error = %v, want conflict", err)
		}
		if repo.deleted {
			t.Fatal("used type was deleted")
		}
	})

	t.Run("deletes unused custom type", func(t *testing.T) {
		repo := &taskTypeRepoStub{
			item: &domain.TaskType{ID: uuid.New(), Code: "custom_type"},
		}
		service := &TaskTypeManagement{types: repo}
		if err := service.Delete(context.Background(), domain.RoleAdmin, repo.item.ID); err != nil {
			t.Fatalf("Delete() error = %v", err)
		}
		if !repo.deleted {
			t.Fatal("unused type was not deleted")
		}
	})
}
