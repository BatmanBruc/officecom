package service

import (
	"context"

	"github.com/google/uuid"

	"officecom/backend/internal/domain"
	"officecom/backend/internal/repository"
)

// ActionService — чтение справочника действий.
type ActionService struct {
	actions repository.ActionRepository
}

// NewActionService создаёт сервис действий.
func NewActionService(actions repository.ActionRepository) *ActionService {
	return &ActionService{actions: actions}
}

// ListActions возвращает действия с поиском и пагинацией.
func (s *ActionService) ListActions(
	ctx context.Context,
	filter repository.ActionFilter,
) ([]domain.Action, int64, error) {
	actions, total, err := s.actions.List(ctx, filter)
	if err != nil {
		return nil, 0, mapRepositoryError(err)
	}
	return actions, total, nil
}

// GetAction возвращает действие по ID.
func (s *ActionService) GetAction(
	ctx context.Context,
	id uuid.UUID,
) (*domain.Action, error) {
	action, err := s.actions.FindByID(ctx, id)
	if err != nil {
		return nil, mapRepositoryError(err)
	}
	return action, nil
}
