package service

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"

	"officecom/backend/internal/domain"
)

// TaskHistoryItem — запись общей истории задачи для интерфейса.
type TaskHistoryItem struct {
	ID        string    `json:"id"`
	Type      string    `json:"type"`
	Message   string    `json:"message"`
	ActorName string    `json:"actor_name,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

// Events возвращает единую историю задачи: статусы, смену услуг и события
// процесса (заправка, комплектующие). Доступна участникам задачи.
func (s *TaskManagement) Events(
	ctx context.Context,
	actorID uuid.UUID,
	role domain.Role,
	taskID uuid.UUID,
) ([]TaskHistoryItem, error) {
	task, err := s.Get(ctx, actorID, role, taskID)
	if err != nil {
		return nil, err
	}
	statuses, err := s.tasks.ListStatusHistory(ctx, taskID)
	if err != nil {
		return nil, mapRepositoryError(err)
	}
	services, err := s.tasks.ListServiceHistory(ctx, taskID)
	if err != nil {
		return nil, mapRepositoryError(err)
	}
	events := make([]domain.TaskEvent, 0)
	if s.events != nil {
		events, err = s.events.ListByTask(ctx, taskID)
		if err != nil {
			return nil, mapRepositoryError(err)
		}
	}

	items := make([]TaskHistoryItem, 0, len(statuses)+len(services)+len(events)+1)
	items = append(items, TaskHistoryItem{
		ID:        "created-" + task.ID.String(),
		Type:      "created",
		Message:   "Задача создана",
		CreatedAt: task.CreatedAt,
	})
	for _, item := range statuses {
		from := item.OldStatus.Label()
		to := item.NewStatus.Label()
		if from == "" {
			from = "—"
		}
		if to == "" {
			to = "—"
		}
		message := fmt.Sprintf("Статус: %s → %s", from, to)
		if reason := strings.TrimSpace(item.Reason); reason != "" {
			message += fmt.Sprintf(" (%s)", reason)
		}
		items = append(items, TaskHistoryItem{
			ID:        item.ID.String(),
			Type:      "status",
			Message:   message,
			ActorName: s.historyActorName(ctx, item.ChangedBy, item.ChangedByName),
			CreatedAt: item.ChangedAt,
		})
	}
	for _, item := range services {
		message := "Услуга"
		switch {
		case item.OldServiceName != "" && item.NewServiceName != "":
			message = fmt.Sprintf("Услуга: %s → %s", item.OldServiceName, item.NewServiceName)
		case item.NewServiceName != "":
			message = "Услуга: " + item.NewServiceName
		case item.OldServiceName != "":
			message = "Услуга снята: " + item.OldServiceName
		}
		if reason := strings.TrimSpace(item.Reason); reason != "" {
			message += fmt.Sprintf(" (%s)", reason)
		}
		items = append(items, TaskHistoryItem{
			ID:        item.ID.String(),
			Type:      "service",
			Message:   message,
			ActorName: s.historyActorName(ctx, item.ChangedBy, item.ChangedByName),
			CreatedAt: item.ChangedAt,
		})
	}
	for _, item := range events {
		items = append(items, TaskHistoryItem{
			ID:        fmt.Sprintf("event-%d", item.ID),
			Type:      item.EventType,
			Message:   item.Message,
			ActorName: item.CreatedByName,
			CreatedAt: item.CreatedAt,
		})
	}
	sort.SliceStable(items, func(left, right int) bool {
		return items[left].CreatedAt.After(items[right].CreatedAt)
	})
	return items, nil
}

func (s *TaskManagement) historyActorName(
	ctx context.Context,
	actorID *uuid.UUID,
	name string,
) string {
	if name = strings.TrimSpace(name); name != "" {
		return name
	}
	if actorID == nil || s.users == nil {
		return ""
	}
	actor, err := s.users.FindByID(ctx, *actorID)
	if err != nil {
		return ""
	}
	return actor.DisplayName()
}

func (s *TaskManagement) recordWorkflowEvent(
	ctx context.Context,
	taskID, actorID uuid.UUID,
	eventType, message string,
) {
	if s.events == nil {
		return
	}
	event := &domain.TaskEvent{
		TaskID:    taskID,
		EventType: eventType,
		Message:   message,
	}
	if actorID != uuid.Nil {
		event.CreatedByID = &actorID
		if s.users != nil {
			if actor, err := s.users.FindByID(ctx, actorID); err == nil {
				event.CreatedByName = actor.DisplayName()
			}
		}
	}
	_ = s.events.Create(ctx, event)
}

func sameEngineerID(left, right *uuid.UUID) bool {
	if left == nil || right == nil {
		return left == nil && right == nil
	}
	return *left == *right
}

func (s *TaskManagement) engineerName(ctx context.Context, engineerID *uuid.UUID) string {
	if engineerID == nil || s.users == nil {
		return ""
	}
	engineer, err := s.users.FindByID(ctx, *engineerID)
	if err != nil {
		return ""
	}
	return engineer.DisplayName()
}

func (s *TaskManagement) recordEngineerTransition(
	ctx context.Context,
	taskID, actorID uuid.UUID,
	oldID, newID *uuid.UUID,
) {
	if sameEngineerID(oldID, newID) {
		return
	}
	oldName := s.engineerName(ctx, oldID)
	newName := s.engineerName(ctx, newID)
	eventType := "engineer_changed"
	message := ""
	switch {
	case oldID == nil:
		eventType = "engineer_assigned"
		message = "Назначен инженер"
		if newName != "" {
			message += ": " + newName
		}
	case newID == nil:
		eventType = "engineer_unassigned"
		message = "Инженер снят"
		if oldName != "" {
			message += ": " + oldName
		}
	default:
		if oldName == "" {
			oldName = "—"
		}
		if newName == "" {
			newName = "—"
		}
		message = fmt.Sprintf("Инженер изменён: %s → %s", oldName, newName)
	}
	s.recordWorkflowEvent(ctx, taskID, actorID, eventType, message)
}

// RecordOrderEngineerAssignments добавляет в историю задач события смены
// исполнителя после массового назначения инженера на заказ.
func (s *TaskManagement) RecordOrderEngineerAssignments(
	ctx context.Context,
	oldTasks []domain.Task,
	engineerID, actorID uuid.UUID,
) {
	for _, task := range oldTasks {
		if task.EngineerID != nil && *task.EngineerID == engineerID {
			continue
		}
		s.recordEngineerTransition(ctx, task.ID, actorID, task.EngineerID, &engineerID)
	}
}

// RecordInitialEngineerAssignments фиксирует инженера у только что созданных
// задач заказа.
func (s *TaskManagement) RecordInitialEngineerAssignments(
	ctx context.Context,
	tasks []domain.Task,
	actorID uuid.UUID,
) {
	for _, task := range tasks {
		if task.EngineerID != nil {
			s.recordEngineerTransition(ctx, task.ID, actorID, nil, task.EngineerID)
		}
	}
}

func (s *TaskManagement) recordProductChanges(
	ctx context.Context,
	taskID, actorID uuid.UUID,
	oldProducts, newProducts []domain.TaskProductItem,
) {
	oldByID := make(map[uuid.UUID]string, len(oldProducts))
	for _, item := range oldProducts {
		if item.ProductID != nil {
			oldByID[*item.ProductID] = item.ProductName
		}
	}
	newByID := make(map[uuid.UUID]string, len(newProducts))
	for _, item := range newProducts {
		if item.ProductID != nil {
			newByID[*item.ProductID] = item.ProductName
		}
	}
	for _, item := range newProducts {
		if item.ProductID == nil {
			continue
		}
		if _, exists := oldByID[*item.ProductID]; exists {
			continue
		}
		s.recordWorkflowEvent(
			ctx, taskID, actorID, "product_added",
			fmt.Sprintf("Установлен товар «%s»", item.ProductName),
		)
	}
	for _, item := range oldProducts {
		if item.ProductID == nil {
			continue
		}
		if _, exists := newByID[*item.ProductID]; exists {
			continue
		}
		s.recordWorkflowEvent(
			ctx, taskID, actorID, "product_removed",
			fmt.Sprintf("Товар «%s» удалён", item.ProductName),
		)
	}
}
