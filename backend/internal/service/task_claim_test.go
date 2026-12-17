package service_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"officecom/backend/internal/domain"
	"officecom/backend/internal/repository"
	"officecom/backend/internal/service"
)

type claimTaskRepo struct {
	repository.TaskRepository
	task   *domain.Task
	err    error
	calls  int
	filter repository.TaskFilter
}

func (r *claimTaskRepo) Claim(_ context.Context, taskID, engineerID uuid.UUID) (*domain.Task, error) {
	r.calls++
	if r.err != nil {
		return nil, r.err
	}
	if r.task.EngineerID != nil {
		return nil, repository.ErrConflict
	}
	r.task.EngineerID = &engineerID
	r.task.Status = domain.TaskStatusInProgress
	return r.task, nil
}
func (r *claimTaskRepo) List(_ context.Context, filter repository.TaskFilter) ([]domain.Task, int64, error) {
	r.filter = filter
	return nil, 0, nil
}

func TestClaimTaskActiveEngineerWithoutCompetencies(t *testing.T) {
	env := newTaskStatusEnv(t, domain.OrderStatusFormed)
	repo := &claimTaskRepo{task: env.task}
	svc := service.NewTaskService(repo, env.orders, nil, nil, env.users, nil, nil)
	task, err := svc.Claim(context.Background(), env.engineer.ID, domain.RoleEngineer, env.task.ID)
	if err != nil || task.EngineerID == nil || *task.EngineerID != env.engineer.ID || task.Status != domain.TaskStatusInProgress {
		t.Fatalf("claim = %+v, %v", task, err)
	}
	if _, err := svc.Claim(context.Background(), env.engineer.ID, domain.RoleEngineer, env.task.ID); !errors.Is(err, service.ErrConflict) {
		t.Fatalf("repeat claim = %v", err)
	}
}

func TestClaimTaskAccessAndRepositoryErrors(t *testing.T) {
	for _, tc := range []struct {
		name          string
		role          domain.Role
		inactive      bool
		repoErr, want error
	}{
		{name: "manager", role: domain.RoleManager, want: service.ErrForbidden},
		{name: "admin", role: domain.RoleAdmin, want: service.ErrForbidden},
		{name: "inactive", role: domain.RoleEngineer, inactive: true, want: service.ErrValidation},
		{name: "conflict", role: domain.RoleEngineer, repoErr: repository.ErrConflict, want: service.ErrConflict},
		{name: "missing", role: domain.RoleEngineer, repoErr: repository.ErrNotFound, want: service.ErrNotFound},
	} {
		t.Run(tc.name, func(t *testing.T) {
			env := newTaskStatusEnv(t, domain.OrderStatusFormed)
			if tc.inactive {
				env.engineer.IsActive = false
				env.users.Update(context.Background(), &env.engineer)
			}
			repo := &claimTaskRepo{task: env.task, err: tc.repoErr}
			svc := service.NewTaskService(repo, env.orders, nil, nil, env.users, nil, nil)
			_, err := svc.Claim(context.Background(), env.engineer.ID, tc.role, env.task.ID)
			if !errors.Is(err, tc.want) {
				t.Fatalf("error = %v, want %v", err, tc.want)
			}
			if (tc.role != domain.RoleEngineer || tc.inactive) && repo.calls != 0 {
				t.Fatal("unauthorized repository claim")
			}
		})
	}
}

func TestEngineerListScopesOwnAndPoolWithoutCompetencies(t *testing.T) {
	env := newTaskStatusEnv(t, domain.OrderStatusFormed)
	repo := &claimTaskRepo{}
	svc := service.NewTaskService(repo, env.orders, nil, nil, env.users, nil, nil)
	other := uuid.New()
	_, _, err := svc.List(context.Background(), env.engineer.ID, domain.RoleEngineer, repository.TaskFilter{EngineerID: &other})
	if err != nil || repo.filter.EngineerID != nil || repo.filter.VisibleToEngineer == nil || *repo.filter.VisibleToEngineer != env.engineer.ID {
		t.Fatalf("filter = %+v, error = %v", repo.filter, err)
	}
}

func TestEngineerCanReadPoolButCannotEditUnclaimedTask(t *testing.T) {
	for _, tc := range []struct {
		name                           string
		status                         domain.OrderStatus
		imported, assigned, standalone bool
		allowed                        bool
	}{
		{name: "formed", status: domain.OrderStatusFormed, allowed: true},
		{name: "draft", status: domain.OrderStatusNew},
		{name: "imported", status: domain.OrderStatusFormed, imported: true},
		{name: "other engineer", status: domain.OrderStatusFormed, assigned: true},
		{name: "standalone", status: domain.OrderStatusFormed, standalone: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			env := newTaskStatusEnv(t, tc.status)
			task := env.tasks.tasks[env.task.ID]
			if tc.imported {
				task.ExternalID = "import"
			}
			if tc.assigned {
				id := uuid.New()
				task.EngineerID = &id
			}
			if tc.standalone {
				task.OrderID = nil
			}
			_, err := env.svc.Get(context.Background(), env.engineer.ID, domain.RoleEngineer, task.ID)
			if (err == nil) != tc.allowed {
				t.Fatalf("get error = %v", err)
			}
			status := domain.TaskStatusInProgress
			_, err = env.svc.Update(context.Background(), service.UpdateTaskInput{ActorID: env.engineer.ID, ActorRole: domain.RoleEngineer, TaskID: task.ID, Status: &status})
			if !errors.Is(err, service.ErrForbidden) {
				t.Fatalf("unclaimed mutation = %v", err)
			}
		})
	}
}
