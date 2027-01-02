package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"officecom/backend/internal/domain"
	"officecom/backend/internal/repository"
)

// TaskServiceSelection — выбор варианта услуги из группы типа задачи.
type TaskServiceSelection struct {
	TaskTypeServiceID *uuid.UUID
	ServiceID         uuid.UUID
	Quantity          int
	Options           map[string]string
}

// TaskProductSelection — выбор конкретного товара для группы товаров типа.
type TaskProductSelection struct {
	TaskTypeProductID uuid.UUID
	ProductID         uuid.UUID
	Quantity          int
}

// CreateTaskInput — создание задачи по типу.
type CreateTaskInput struct {
	ActorID    uuid.UUID
	ActorRole  domain.Role
	OrderID    uuid.UUID
	TaskTypeID uuid.UUID

	EngineerID        *uuid.UUID
	EquipmentIDs      []uint64
	ServiceSelections []TaskServiceSelection
	ProductSelections []TaskProductSelection
	Comment           string
	DueDate           *time.Time
	Attributes        map[string]any
}

// CreateStandaloneTaskInput — отдельная задача без заказа.
type CreateStandaloneTaskInput struct {
	ActorID           uuid.UUID
	ActorRole         domain.Role
	TaskTypeID        uuid.UUID
	EngineerID        *uuid.UUID
	EquipmentIDs      []uint64
	ServiceSelections []TaskServiceSelection
	ProductSelections []TaskProductSelection
	Comment           string
	DueDate           *time.Time
	Attributes        map[string]any
}

// UpdateTaskInput — изменение статуса и исполнителя задачи.
type UpdateTaskInput struct {
	ActorID   uuid.UUID
	ActorRole domain.Role
	TaskID    uuid.UUID

	EngineerID     *uuid.UUID
	ClearEngineer  bool
	Status         *domain.TaskStatus
	WorkDone       *string
	PostponeReason *string
	ReturnReason   *string
	RefundAmount   *float64
	RefundFinal    *bool
	Comment        *string
	DueDate        *time.Time
	Attributes     *map[string]any
}

// ChangeTaskServiceInput — замена выбранной услуги из группы.
type ChangeTaskServiceInput struct {
	ActorID           uuid.UUID
	ActorRole         domain.Role
	TaskID            uuid.UUID
	TaskTypeServiceID uuid.UUID
	ServiceID         uuid.UUID
	Reason            string
}

// UpdateTaskCompositionInput — изменение услуг и товаров задачи.
type UpdateTaskCompositionInput struct {
	ActorID   uuid.UUID
	ActorRole domain.Role
	TaskID    uuid.UUID

	Services *[]TaskServiceSelection
	Products *[]TaskProductSelection
	Reason   string
}

// UpdateTaskServiceQuantityInput — изменение количества выбранной услуги задачи.
type UpdateTaskServiceQuantityInput struct {
	ActorID       uuid.UUID
	ActorRole     domain.Role
	TaskID        uuid.UUID
	TaskServiceID uint64
	Quantity      int
	Reason        string
}

// AddTaskProductInput — добавление товара в задачу.
type AddTaskProductInput struct {
	ActorID   uuid.UUID
	ActorRole domain.Role
	TaskID    uuid.UUID
	ProductID uuid.UUID
	Quantity  int
}

// RemoveTaskServiceInput — удаление услуги из задачи.
type RemoveTaskServiceInput struct {
	ActorID       uuid.UUID
	ActorRole     domain.Role
	TaskID        uuid.UUID
	TaskServiceID uint64
}

// UpdateTaskProductQuantityInput — изменение количества товара задачи.
type UpdateTaskProductQuantityInput struct {
	ActorID       uuid.UUID
	ActorRole     domain.Role
	TaskID        uuid.UUID
	TaskProductID uint64
	Quantity      int
}

// RemoveTaskProductInput — удаление товара из задачи.
type RemoveTaskProductInput struct {
	ActorID       uuid.UUID
	ActorRole     domain.Role
	TaskID        uuid.UUID
	TaskProductID uint64
}

// TaskManagement — бизнес-логика задач.
type TaskManagement struct {
	tasks           repository.TaskRepository
	orders          repository.OrderRepository
	services        repository.ServiceRepository
	products        repository.ProductRepository
	users           repository.UserRepository
	clientEquipment repository.ClientEquipmentRepository
	equipment       repository.EquipmentRepository
	equipmentTypes  repository.EquipmentTypeRepository
	taskTypes       repository.TaskTypeRepository
	returns         repository.ReturnRepository
	events          repository.TaskEventRepository
	attachments     attachmentStorageCleanup
}

// NewTaskService создаёт сервис задач.
func NewTaskService(
	tasks repository.TaskRepository,
	orders repository.OrderRepository,
	services repository.ServiceRepository,
	products repository.ProductRepository,
	users repository.UserRepository,
	clientEquipment repository.ClientEquipmentRepository,
	taskTypes repository.TaskTypeRepository,
) *TaskManagement {
	return &TaskManagement{
		tasks: tasks, orders: orders, services: services, products: products,
		users: users, clientEquipment: clientEquipment, taskTypes: taskTypes,
	}
}

// WithReturns подключает репозиторий отдельных возвратов.
func (s *TaskManagement) WithReturns(returns repository.ReturnRepository) *TaskManagement {
	s.returns = returns
	return s
}

// WithEvents подключает журнал событий задачи.
func (s *TaskManagement) WithEvents(events repository.TaskEventRepository) *TaskManagement {
	s.events = events
	return s
}

// WithEquipment подключает репозиторий оборудования.
func (s *TaskManagement) WithEquipment(equipment repository.EquipmentRepository) *TaskManagement {
	s.equipment = equipment
	return s
}

// WithEquipmentTypes подключает репозиторий типов оборудования.
func (s *TaskManagement) WithEquipmentTypes(
	equipmentTypes repository.EquipmentTypeRepository,
) *TaskManagement {
	s.equipmentTypes = equipmentTypes
	return s
}

// WithAttachments подключает очистку файлов при удалении задачи.
func (s *TaskManagement) WithAttachments(
	attachments attachmentStorageCleanup,
) *TaskManagement {
	s.attachments = attachments
	return s
}

// Create создаёт задачу строго по шаблону типа задачи.
func (s *TaskManagement) Create(ctx context.Context, input CreateTaskInput) (*domain.Task, error) {
	order, err := s.orders.FindByID(ctx, input.OrderID)
	if err != nil {
		return nil, mapRepositoryError(err)
	}
	task, err := s.Build(ctx, order, input)
	if err != nil {
		return nil, err
	}
	if err := s.tasks.Create(ctx, task); err != nil {
		return nil, mapRepositoryError(err)
	}
	for _, item := range task.Equipment {
		name := strings.TrimSpace(item.EquipmentName)
		if name == "" {
			name = item.EquipmentBarcode
		}
		if err := s.orders.AddEquipment(ctx, &domain.OrderEquipment{
			OrderID: order.ID,
			Name:    name,
			Barcode: item.EquipmentBarcode,
		}); err != nil {
			return nil, mapRepositoryError(err)
		}
	}
	if err := s.recordTaskEvent(
		ctx, order.ID, input.ActorID, "task_added",
		fmt.Sprintf("Добавлена задача «%s»", task.TaskTypeName),
	); err != nil {
		return nil, err
	}
	if err := syncOrderWorkStatus(ctx, s.orders, order.ID, input.ActorID); err != nil {
		return nil, err
	}
	if task.EngineerID != nil {
		s.recordEngineerTransition(ctx, task.ID, input.ActorID, nil, task.EngineerID)
	}
	return s.tasks.FindByID(ctx, task.ID)
}

// CreateStandaloneTask создаёт задачу без заказа по шаблону типа задачи.
func (s *TaskManagement) CreateStandaloneTask(
	ctx context.Context,
	input CreateStandaloneTaskInput,
) (*domain.Task, error) {
	if input.ActorRole != domain.RoleManager && input.ActorRole != domain.RoleAdmin {
		return nil, fmt.Errorf("%w: создавать задачи может менеджер или администратор", ErrForbidden)
	}
	comment := strings.TrimSpace(input.Comment)
	if len(comment) > maxCommentLength {
		return nil, invalid("описание задачи слишком длинное")
	}
	taskType, err := s.taskTypes.FindByID(ctx, input.TaskTypeID)
	if err != nil {
		return nil, mapRepositoryError(err)
	}
	if !taskType.IsActive {
		return nil, invalid("тип задачи недоступен")
	}
	if input.EngineerID != nil {
		if err := s.ensureEngineer(ctx, *input.EngineerID); err != nil {
			return nil, err
		}
	}
	equipment, err := s.buildEquipment(ctx, &domain.Order{}, taskType, input.EquipmentIDs)
	if err != nil {
		return nil, err
	}
	services, err := s.buildServices(ctx, taskType, input.ServiceSelections)
	if err != nil {
		return nil, err
	}
	products, err := s.buildProducts(ctx, taskType, input.ProductSelections)
	if err != nil {
		return nil, err
	}
	attributes, err := normalizeTaskTypeAttributes(taskType, input.Attributes)
	if err != nil {
		return nil, err
	}
	task := &domain.Task{
		ID:            uuid.New(),
		TaskTypeID:    &taskType.ID,
		TaskTypeName:  taskType.Name,
		EngineerID:    input.EngineerID,
		Status:        domain.TaskStatusCreated,
		Equipment:     equipment,
		Services:      services,
		Products:      products,
		Attributes:    attributes,
		ClientComment: comment,
		DueDate:       input.DueDate,
	}
	if err := s.tasks.Create(ctx, task); err != nil {
		return nil, mapRepositoryError(err)
	}
	if task.EngineerID != nil {
		s.recordEngineerTransition(ctx, task.ID, input.ActorID, nil, task.EngineerID)
	}
	return s.tasks.FindByID(ctx, task.ID)
}

// Build validates a task against its template and builds it without saving.
func (s *TaskManagement) Build(
	ctx context.Context,
	order *domain.Order,
	input CreateTaskInput,
) (*domain.Task, error) {
	if input.ActorRole != domain.RoleManager && input.ActorRole != domain.RoleAdmin {
		return nil, fmt.Errorf("%w: создавать задачи может менеджер или администратор", ErrForbidden)
	}
	if order != nil && order.Status == domain.OrderStatusCompleted {
		return nil, conflict("нельзя добавлять задачи в завершённый заказ")
	}
	taskType, err := s.taskTypes.FindByID(ctx, input.TaskTypeID)
	if err != nil {
		return nil, mapRepositoryError(err)
	}
	if !taskType.IsActive {
		return nil, invalid("тип задачи недоступен")
	}
	if input.EngineerID != nil {
		if err := s.ensureEngineer(ctx, *input.EngineerID); err != nil {
			return nil, err
		}
	}

	equipment, err := s.buildEquipment(ctx, order, taskType, input.EquipmentIDs)
	if err != nil {
		return nil, err
	}
	services, err := s.buildServices(ctx, taskType, input.ServiceSelections)
	if err != nil {
		return nil, err
	}
	products, err := s.buildProducts(ctx, taskType, input.ProductSelections)
	if err != nil {
		return nil, err
	}
	attributes, err := normalizeTaskTypeAttributes(taskType, input.Attributes)
	if err != nil {
		return nil, err
	}

	task := &domain.Task{
		ID:            uuid.New(),
		OrderID:       &order.ID,
		TaskTypeID:    &taskType.ID,
		TaskTypeName:  taskType.Name,
		EngineerID:    input.EngineerID,
		Status:        domain.TaskStatusCreated,
		ClientComment: strings.TrimSpace(input.Comment),
		DueDate:       input.DueDate,
		Equipment:     equipment,
		Services:      services,
		Products:      products,
		Attributes:    attributes,
	}
	return task, nil
}

// List возвращает задачи с ролевой фильтрацией.
func (s *TaskManagement) List(
	ctx context.Context,
	actorID uuid.UUID,
	role domain.Role,
	filter repository.TaskFilter,
) ([]domain.Task, int64, error) {
	switch role {
	case domain.RoleEngineer:
		filter.EngineerID = nil
		filter.VisibleToEngineer = &actorID
	case domain.RoleManager, domain.RoleAdmin:
	default:
		return nil, 0, fmt.Errorf("%w: просмотр задач недоступен", ErrForbidden)
	}
	items, total, err := s.tasks.List(ctx, filter)
	if err != nil {
		return nil, 0, mapRepositoryError(err)
	}
	return items, total, nil
}

// Get возвращает задачу.
func (s *TaskManagement) Get(
	ctx context.Context,
	actorID uuid.UUID,
	role domain.Role,
	taskID uuid.UUID,
) (*domain.Task, error) {
	task, err := s.tasks.FindByID(ctx, taskID)
	if err != nil {
		return nil, mapRepositoryError(err)
	}
	if err := ensureTaskAccess(task, actorID, role); err != nil {
		if role != domain.RoleEngineer || task.EngineerID != nil || task.ExternalID != "" {
			return nil, err
		}
		if task.OrderID == nil {
			if !isEditableStandaloneTask(task) {
				return nil, err
			}
			return task, nil
		}
		order, orderErr := s.orders.FindByID(ctx, *task.OrderID)
		if orderErr != nil {
			return nil, mapRepositoryError(orderErr)
		}
		if order.Status != domain.OrderStatusFormed || order.ExternalID != "" {
			return nil, err
		}
	}
	return task, nil
}

// Claim lets an active engineer take an available task without competency checks.
func (s *TaskManagement) Claim(ctx context.Context, actorID uuid.UUID, role domain.Role, taskID uuid.UUID) (*domain.Task, error) {
	if role != domain.RoleEngineer {
		return nil, fmt.Errorf("%w: взять задачу может только инженер", ErrForbidden)
	}
	if err := s.ensureEngineer(ctx, actorID); err != nil {
		return nil, err
	}
	task, err := s.tasks.Claim(ctx, taskID, actorID)
	if err != nil {
		return nil, mapRepositoryError(err)
	}
	s.recordEngineerTransition(ctx, task.ID, actorID, nil, task.EngineerID)
	return task, nil
}

// Update изменяет статус, исполнителя и результат задачи.
func (s *TaskManagement) Update(ctx context.Context, input UpdateTaskInput) (*domain.Task, error) {
	task, err := s.tasks.FindByID(ctx, input.TaskID)
	if err != nil {
		return nil, mapRepositoryError(err)
	}
	if err := ensureTaskAccess(task, input.ActorID, input.ActorRole); err != nil {
		return nil, err
	}
	var order *domain.Order
	if task.OrderID != nil {
		order, err = s.orders.FindByID(ctx, *task.OrderID)
		if err != nil {
			return nil, mapRepositoryError(err)
		}
	}
	// Импортированные задачи живут без заказа и доступны только для просмотра.
	if order == nil && !isEditableStandaloneTask(task) {
		return nil, conflict("импортированная задача доступна только для просмотра")
	}
	if order != nil && order.Status == domain.OrderStatusCompleted {
		hasOpenReturn := hasOpenTaskReturn(task)
		statusChangeAllowed := input.Status != nil &&
			(*input.Status == domain.TaskStatusReturned || hasOpenReturn)
		assigningReturned := task.Status == domain.TaskStatusReturned &&
			input.Status == nil &&
			(input.EngineerID != nil || input.ClearEngineer)
		returnedToWork := task.Status == domain.TaskStatusReturned &&
			input.Status != nil &&
			*input.Status == domain.TaskStatusInProgress
		if !statusChangeAllowed && !assigningReturned && !returnedToWork {
			return nil, conflict("нельзя изменять задачу завершённого заказа")
		}
	}
	if task.Status == domain.TaskStatusReturned {
		assigningEngineer := input.EngineerID != nil || input.ClearEngineer
		if input.Status == nil && !assigningEngineer {
			return nil, conflict("задача уже возвращена")
		}
		if input.Status != nil && *input.Status != domain.TaskStatusInProgress {
			return nil, conflict("задача уже возвращена")
		}
		if input.Status != nil &&
			*input.Status == domain.TaskStatusInProgress &&
			len(task.Returns) > 0 && task.Returns[0].Final {
			return nil, conflict("нельзя вернуть в работу задачу с окончательным возвратом")
		}
	}
	if input.ActorRole == domain.RoleEngineer &&
		(input.ReturnReason != nil || input.RefundAmount != nil || input.RefundFinal != nil) {
		return nil, fmt.Errorf("%w: инженер не может менять данные возврата", ErrForbidden)
	}
	if input.Attributes != nil {
		if task.TaskTypeID == nil {
			if len(*input.Attributes) > 0 {
				return nil, invalid("у задачи нет типа для кастомных полей")
			}
			task.Attributes = domain.JSONB(`{}`)
		} else {
			taskType, err := s.taskTypes.FindByID(ctx, *task.TaskTypeID)
			if err != nil {
				return nil, mapRepositoryError(err)
			}
			attributes, err := normalizeTaskTypeAttributes(taskType, *input.Attributes)
			if err != nil {
				return nil, err
			}
			task.Attributes = attributes
		}
	}

	oldStatus := task.Status
	oldPostponeReason := task.PostponeReason
	oldEngineerID := task.EngineerID
	if input.ClearEngineer {
		if input.ActorRole != domain.RoleManager && input.ActorRole != domain.RoleAdmin {
			return nil, fmt.Errorf("%w: снимать исполнителя может менеджер", ErrForbidden)
		}
		task.EngineerID = nil
	} else if input.EngineerID != nil {
		if input.ActorRole != domain.RoleManager && input.ActorRole != domain.RoleAdmin {
			return nil, fmt.Errorf("%w: назначать исполнителя может менеджер", ErrForbidden)
		}
		if err := s.ensureEngineer(ctx, *input.EngineerID); err != nil {
			return nil, err
		}
		task.EngineerID = input.EngineerID
	}
	if input.Status != nil {
		if !input.Status.Valid() {
			return nil, invalid("неизвестный статус задачи")
		}
		if input.ActorRole == domain.RoleEngineer &&
			*input.Status != domain.TaskStatusInProgress &&
			*input.Status != domain.TaskStatusPostponed &&
			*input.Status != domain.TaskStatusDone {
			return nil, fmt.Errorf(
				"%w: инженер может перевести задачу в работу, отложить или выполнить",
				ErrForbidden,
			)
		}
		if *input.Status != task.Status && !task.Status.CanTransitionTo(*input.Status) {
			return nil, conflict(
				"нельзя перевести задачу из статуса %q в %q",
				task.Status, *input.Status,
			)
		}
		task.Status = *input.Status
	}
	if task.Status == domain.TaskStatusInProgress && task.EngineerID == nil {
		if input.Status != nil && *input.Status == domain.TaskStatusInProgress {
			return nil, invalid("для перевода в работу назначьте инженера")
		}
		task.Status = domain.TaskStatusCreated
	}
	if task.Status == domain.TaskStatusInProgress && order != nil &&
		order.Status != domain.OrderStatusFormed &&
		!(oldStatus == domain.TaskStatusReturned &&
			(order.Status == domain.OrderStatusReady || order.Status == domain.OrderStatusCompleted)) {
		return nil, conflict("взять задачу в работу можно только после оформления заказа")
	}
	if input.PostponeReason != nil {
		reason := strings.TrimSpace(*input.PostponeReason)
		if len(reason) > maxCommentLength {
			return nil, invalid("причина откладывания слишком длинная")
		}
		task.PostponeReason = reason
	}
	returnReason := ""
	if input.ReturnReason != nil {
		returnReason = strings.TrimSpace(*input.ReturnReason)
		if len(returnReason) > maxCommentLength {
			return nil, invalid("причина возврата слишком длинная")
		}
	}
	refundAmount := 0.0
	if input.RefundAmount != nil {
		if *input.RefundAmount < 0 {
			return nil, invalid("сумма возврата не может быть отрицательной")
		}
		refundAmount = *input.RefundAmount
	}
	refundFinal := false
	if input.RefundFinal != nil {
		refundFinal = *input.RefundFinal
	}
	returning := input.Status != nil && *input.Status == domain.TaskStatusReturned
	if returning {
		if order == nil {
			return nil, conflict("возврат доступен только для задач заказа")
		}
		if order.Status != domain.OrderStatusCompleted ||
			!returnablePaymentStatus(order.PaymentStatus) {
			return nil, conflict(
				"возврат задачи доступен только после оплаты и завершения заказа",
			)
		}
	}
	if returning && refundFinal {
		// Окончательный возврат — это финальный отказ задачи.
		task.Status = domain.TaskStatusRefused
	}
	if task.Status == domain.TaskStatusPostponed && strings.TrimSpace(task.PostponeReason) == "" {
		return nil, invalid("для статуса «Отложен» укажите причину")
	}
	if input.Status != nil &&
		(*input.Status == domain.TaskStatusRefused || *input.Status == domain.TaskStatusReturned) &&
		returnReason == "" {
		return nil, invalid("для отказа или возврата укажите причину")
	}
	if task.Status != domain.TaskStatusPostponed {
		task.PostponeReason = ""
	}
	if input.WorkDone != nil {
		workDone := strings.TrimSpace(*input.WorkDone)
		if len(workDone) > maxCommentLength {
			return nil, invalid("описание работы слишком длинное")
		}
		task.WorkDone = workDone
	}
	if input.Comment != nil {
		comment := strings.TrimSpace(*input.Comment)
		if len(comment) > maxCommentLength {
			return nil, invalid("комментарий слишком длинный")
		}
		task.ClientComment = comment
	}
	if input.DueDate != nil {
		task.DueDate = input.DueDate
	}

	now := time.Now().UTC()
	if oldStatus != domain.TaskStatusPostponed && task.Status == domain.TaskStatusPostponed {
		if task.WorkStartedAt != nil && task.WorkStoppedAt == nil {
			task.WorkStoppedAt = &now
		}
		if task.RefillStartedAt != nil && task.RefillFinishedAt == nil {
			task.RefillFinishedAt = &now
		}
	}
	if oldStatus == domain.TaskStatusPostponed && task.Status == domain.TaskStatusInProgress &&
		task.WorkStoppedAt != nil {
		if task.WorkStartedAt != nil {
			paused := now.Sub(*task.WorkStoppedAt)
			if paused > 0 {
				task.WorkPausedSeconds += int(paused.Seconds())
			}
		}
		task.WorkStoppedAt = nil
	}
	if task.Status == domain.TaskStatusInProgress && task.WorkStartedAt == nil {
		task.WorkStartedAt = &now
	}
	if task.Status == domain.TaskStatusDone {
		if strings.TrimSpace(task.WorkDone) == "" {
			return nil, invalid("для завершения задачи заполните, что сделано")
		}
		task.CompletedAt = &now
		if task.WorkStartedAt == nil {
			task.WorkStartedAt = &now
		}
		task.WorkStoppedAt = nil
		if task.RefillStartedAt != nil && task.RefillFinishedAt == nil {
			task.RefillFinishedAt = &now
		}
	} else {
		task.CompletedAt = nil
	}
	if oldStatus != domain.TaskStatusDone && task.Status == domain.TaskStatusDone {
		if err := s.ensureCashRegisterRegistrationNumber(ctx, task); err != nil {
			return nil, err
		}
	}
	if err := s.tasks.Update(ctx, task); err != nil {
		return nil, mapRepositoryError(err)
	}
	s.recordEngineerTransition(ctx, task.ID, input.ActorID, oldEngineerID, task.EngineerID)
	if task.Status == domain.TaskStatusDone {
		if err := s.syncCashRegisterRequisites(ctx, task); err != nil {
			return nil, err
		}
	}
	if oldStatus != task.Status || oldPostponeReason != task.PostponeReason {
		actorName := ""
		if actor, err := s.users.FindByID(ctx, input.ActorID); err == nil {
			actorName = actor.DisplayName()
		}
		reason := returnReason
		if reason == "" && input.PostponeReason != nil {
			reason = strings.TrimSpace(*input.PostponeReason)
		}
		history := &domain.TaskStatusHistory{
			TaskID:            task.ID,
			OldStatus:         oldStatus,
			NewStatus:         task.Status,
			OldPostponeReason: oldPostponeReason,
			NewPostponeReason: task.PostponeReason,
			Reason:            reason,
			ChangedBy:         &input.ActorID,
			ChangedByName:     actorName,
		}
		if err := s.tasks.AddStatusHistory(ctx, history); err != nil {
			return nil, mapRepositoryError(err)
		}
	}
	if returning {
		if s.returns == nil {
			return nil, fmt.Errorf("returns repository is not configured")
		}
		taskTotal := taskValue(task)
		if refundAmount == 0 {
			refundAmount = taskTotal
		}
		if refundAmount > taskTotal {
			return nil, invalid("сумма возврата не может превышать стоимость задачи")
		}
		latest, err := s.returns.FindLatestByTask(ctx, task.ID)
		createdReturn := false
		switch {
		case err == nil && !latest.Final:
			latest.Reason = returnReason
			latest.Amount = refundAmount
			latest.Final = refundFinal
			if err := s.returns.Update(ctx, latest); err != nil {
				return nil, mapRepositoryError(err)
			}
		case err != nil && !errors.Is(err, repository.ErrNotFound):
			return nil, mapRepositoryError(err)
		default:
			item := &domain.OrderReturn{
				OrderID:     *task.OrderID,
				TargetType:  domain.ReturnTargetTask,
				TaskID:      &task.ID,
				Reason:      returnReason,
				Final:       refundFinal,
				Amount:      refundAmount,
				CreatedByID: &input.ActorID,
			}
			if err := s.returns.Create(ctx, item); err != nil {
				return nil, mapRepositoryError(err)
			}
			createdReturn = true
		}
		if err := s.orders.RecalculateTotal(ctx, *task.OrderID); err != nil {
			return nil, mapRepositoryError(err)
		}
		eventType := "return_updated"
		action := "Изменён возврат задачи"
		if createdReturn {
			eventType = "return_created"
			action = "Оформлен возврат задачи"
		}
		if refundFinal {
			eventType = "return_finalized"
			action = "Оформлен окончательный возврат задачи"
		}
		if err := s.recordTaskEvent(
			ctx, *task.OrderID, input.ActorID, eventType,
			fmt.Sprintf(
				"%s «%s» на сумму %.2f %s",
				action, task.TaskTypeName, refundAmount, order.Currency,
			),
		); err != nil {
			return nil, err
		}
	}
	if order != nil {
		if err := syncOrderWorkStatus(ctx, s.orders, order.ID, input.ActorID); err != nil {
			return nil, err
		}
	}
	return s.tasks.FindByID(ctx, task.ID)
}

func (s *TaskManagement) ensureCashRegisterRegistrationNumber(
	ctx context.Context,
	task *domain.Task,
) error {
	if task.TaskTypeID == nil || s.taskTypes == nil {
		return nil
	}
	taskType, err := s.taskTypes.FindByID(ctx, *task.TaskTypeID)
	if err != nil {
		return mapRepositoryError(err)
	}
	if taskType.Code != "cash_register_registration" {
		return nil
	}
	attributes := decodeAttributes(task.Attributes)
	value, ok := attributes["registratsionnyy_nomer"]
	if !ok || strings.TrimSpace(fmt.Sprint(value)) == "" {
		return invalid("укажите регистрационный номер кассы")
	}
	return nil
}

var cashRegisterEquipmentSourceKeys = map[string]string{
	"model_kassy":         "model",
	"organizatsiya":       "organization",
	"adres_ustanovki":     "address",
	"mesto_ustanovki":     "place",
	"srok_fn":             "fn_term",
	"srok_fd":             "ofd_term",
	"nalogooblozhenie":    "taxation",
	"aktsiz":              "excise",
	"markirovannyy_tovar": "marked",
}

func normalizeTaskFieldLabel(label string) string {
	value := strings.ToLower(strings.TrimSpace(label))
	value = strings.ReplaceAll(value, "ё", "е")
	return strings.Join(strings.Fields(value), " ")
}

func cashRegisterEquipmentAttributes(
	taskType *domain.TaskType,
	equipmentType *domain.EquipmentType,
	taskAttributes map[string]any,
) map[string]any {
	result := make(map[string]any)
	if taskType == nil || equipmentType == nil {
		return result
	}

	taskFieldsByKey := make(map[string]domain.TaskTypeField, len(taskType.Fields))
	taskFieldsByLabel := make(map[string]domain.TaskTypeField, len(taskType.Fields))
	for _, field := range taskType.Fields {
		if !field.IsActive {
			continue
		}
		taskFieldsByKey[field.FieldKey] = field
		taskFieldsByLabel[normalizeTaskFieldLabel(field.Label)] = field
	}

	for _, field := range equipmentType.Fields {
		if !field.IsActive ||
			!field.Scope.AppliesTo(domain.EquipmentFieldScopeEquipment) {
			continue
		}
		sourceKey := ""
		if mappedKey, exists := cashRegisterEquipmentSourceKeys[field.FieldKey]; exists {
			if _, ok := taskFieldsByKey[mappedKey]; ok {
				sourceKey = mappedKey
			}
		}
		if sourceKey == "" {
			if _, exists := taskFieldsByKey[field.FieldKey]; exists {
				sourceKey = field.FieldKey
			}
		}
		if sourceKey == "" {
			if source, exists := taskFieldsByLabel[normalizeTaskFieldLabel(field.Label)]; exists {
				sourceKey = source.FieldKey
			}
		}
		if sourceKey == "" {
			continue
		}
		if value, exists := taskAttributes[sourceKey]; exists {
			result[field.FieldKey] = value
		}
	}
	return result
}

func (s *TaskManagement) syncCashRegisterRequisites(
	ctx context.Context,
	task *domain.Task,
) error {
	if task.TaskTypeID == nil ||
		s.taskTypes == nil ||
		s.clientEquipment == nil ||
		s.equipment == nil ||
		s.equipmentTypes == nil {
		return nil
	}
	taskType, err := s.taskTypes.FindByID(ctx, *task.TaskTypeID)
	if err != nil {
		return mapRepositoryError(err)
	}
	if taskType.Code != "cash_register_registration" {
		return nil
	}
	taskAttributes := decodeAttributes(task.Attributes)

	for _, link := range task.Equipment {
		equipment, err := s.cashRegisterEquipmentForLink(ctx, link)
		if err != nil {
			return mapRepositoryError(err)
		}
		if equipment == nil {
			continue
		}
		equipmentType, err := s.equipmentTypes.FindTypeByID(
			ctx,
			equipment.TypeID,
		)
		if err != nil {
			return mapRepositoryError(err)
		}
		values := cashRegisterEquipmentAttributes(
			taskType,
			equipmentType,
			taskAttributes,
		)
		if len(values) == 0 {
			continue
		}
		attributes := decodeAttributes(equipment.Attributes)
		for key, value := range values {
			attributes[key] = value
		}
		raw, err := json.Marshal(attributes)
		if err != nil {
			return fmt.Errorf("сохранить поля оборудования: %w", err)
		}
		equipment.Attributes = domain.JSONB(raw)
		if err := s.equipment.Update(ctx, equipment); err != nil {
			return mapRepositoryError(err)
		}
	}
	return s.syncCashRegisterProduct(ctx, task, taskAttributes)
}

func (s *TaskManagement) syncCashRegisterProduct(
	ctx context.Context,
	task *domain.Task,
	taskAttributes map[string]any,
) error {
	if s.products == nil {
		return nil
	}
	productID := cashRegisterTaskProductID(task, taskAttributes)
	if productID == nil {
		return nil
	}
	values := cashRegisterProductRequisites(taskAttributes)
	if len(values) == 0 {
		return nil
	}
	product, err := s.products.FindByID(ctx, *productID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil
		}
		return mapRepositoryError(err)
	}
	attributes := decodeAttributes(product.Attributes)
	for key, value := range values {
		attributes[key] = value
	}
	raw, err := json.Marshal(attributes)
	if err != nil {
		return fmt.Errorf("сохранить реквизиты товара: %w", err)
	}
	product.Attributes = domain.JSONB(raw)
	if err := s.products.Update(ctx, product); err != nil {
		return mapRepositoryError(err)
	}
	return nil
}

type cashRegisterWorkflowStep struct {
	Selection struct {
		Kind string `json:"kind"`
		ID   string `json:"id"`
	} `json:"selection"`
}

func cashRegisterTaskProductID(
	task *domain.Task,
	taskAttributes map[string]any,
) *uuid.UUID {
	rawValue, ok := taskAttributes["workflow_steps"]
	if !ok {
		return nil
	}
	raw, ok := rawValue.(string)
	if !ok || strings.TrimSpace(raw) == "" {
		return nil
	}
	var workflow struct {
		Step2 cashRegisterWorkflowStep `json:"step2"`
	}
	if err := json.Unmarshal([]byte(raw), &workflow); err != nil {
		return nil
	}
	if workflow.Step2.Selection.Kind != "product" ||
		strings.TrimSpace(workflow.Step2.Selection.ID) == "" {
		return nil
	}
	productID, err := uuid.Parse(strings.TrimSpace(workflow.Step2.Selection.ID))
	if err != nil {
		return nil
	}
	for _, item := range task.Products {
		if item.ProductID != nil && *item.ProductID == productID {
			return &productID
		}
	}
	return nil
}

func cashRegisterProductRequisites(taskAttributes map[string]any) map[string]any {
	result := make(map[string]any)
	for _, key := range []string{"registratsionnyy_nomer", "zavodskoy_nomer_fn"} {
		value, ok := taskAttributes[key]
		if !ok || value == nil {
			continue
		}
		if strings.TrimSpace(fmt.Sprint(value)) == "" {
			continue
		}
		result[key] = value
	}
	return result
}

func (s *TaskManagement) cashRegisterEquipmentForLink(
	ctx context.Context,
	link domain.TaskEquipment,
) (*domain.Equipment, error) {
	if link.ClientEquipmentID != nil {
		item, err := s.clientEquipment.FindByID(ctx, *link.ClientEquipmentID)
		if err == nil {
			if item.Equipment != nil {
				return item.Equipment, nil
			}
		} else if !errors.Is(err, repository.ErrNotFound) {
			return nil, err
		}
	}

	barcode := strings.TrimSpace(link.EquipmentBarcode)
	if barcode == "" {
		return nil, nil
	}
	item, err := s.clientEquipment.FindByBarcode(ctx, barcode)
	if err == nil {
		if item.Equipment != nil {
			return item.Equipment, nil
		}
	} else if !errors.Is(err, repository.ErrNotFound) {
		return nil, err
	}

	equipment, err := s.equipment.FindByBarcode(ctx, barcode)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return equipment, nil
}

// FinalizeTaskReturn переводит возвращённую задачу в финальный отказ, когда
// возврат становится окончательным.
func (s *TaskManagement) FinalizeTaskReturn(
	ctx context.Context,
	taskID, actorID uuid.UUID,
	reason string,
) error {
	task, err := s.tasks.FindByID(ctx, taskID)
	if err != nil {
		return mapRepositoryError(err)
	}
	if task.Status == domain.TaskStatusRefused {
		return nil
	}
	if task.Status != domain.TaskStatusReturned {
		return conflict("задача не находится в статусе «Возвращен»")
	}

	oldStatus := task.Status
	task.Status = domain.TaskStatusRefused
	task.CompletedAt = nil
	if err := s.tasks.Update(ctx, task); err != nil {
		return mapRepositoryError(err)
	}

	actorName := ""
	if actor, err := s.users.FindByID(ctx, actorID); err == nil {
		actorName = actor.DisplayName()
	}
	history := &domain.TaskStatusHistory{
		TaskID:        task.ID,
		OldStatus:     oldStatus,
		NewStatus:     task.Status,
		Reason:        strings.TrimSpace(reason),
		ChangedBy:     &actorID,
		ChangedByName: actorName,
	}
	if err := s.tasks.AddStatusHistory(ctx, history); err != nil {
		return mapRepositoryError(err)
	}
	if task.OrderID == nil {
		return nil
	}
	return syncOrderWorkStatus(ctx, s.orders, *task.OrderID, actorID)
}

// UpdateComposition меняет услуги и/или товары задачи в рамках шаблона.
func (s *TaskManagement) UpdateComposition(
	ctx context.Context,
	input UpdateTaskCompositionInput,
) (*domain.Task, error) {
	if input.Services == nil && input.Products == nil {
		return nil, invalid("не переданы услуги или товары")
	}
	task, err := s.tasks.FindByID(ctx, input.TaskID)
	if err != nil {
		return nil, mapRepositoryError(err)
	}
	if err := ensureTaskAccess(task, input.ActorID, input.ActorRole); err != nil {
		return nil, err
	}
	var order *domain.Order
	if task.OrderID != nil {
		order, err = s.orders.FindByID(ctx, *task.OrderID)
		if err != nil {
			return nil, mapRepositoryError(err)
		}
	}
	if order == nil && !isEditableStandaloneTask(task) {
		return nil, conflict("импортированная задача доступна только для просмотра")
	}
	if order != nil && order.Status == domain.OrderStatusCompleted && !hasOpenTaskReturn(task) {
		return nil, conflict("нельзя изменять задачу завершённого заказа")
	}
	if task.Status == domain.TaskStatusDone || task.Status == domain.TaskStatusReturned {
		return nil, conflict("нельзя изменять выполненную или возвращённую задачу")
	}
	if task.TaskTypeID == nil {
		return nil, invalid("у задачи не задан тип")
	}
	taskType, err := s.taskTypes.FindByID(ctx, *task.TaskTypeID)
	if err != nil {
		return nil, mapRepositoryError(err)
	}

	servicesChanged := false
	var oldServices []domain.TaskServiceItem
	if input.Services != nil {
		services, err := s.buildServices(ctx, taskType, *input.Services)
		if err != nil {
			return nil, err
		}
		oldServices = task.Services
		task.Services = services
		servicesChanged = true
	}
	productsChanged := false
	var oldProducts []domain.TaskProductItem
	if input.Products != nil {
		products, err := s.buildProducts(ctx, taskType, *input.Products)
		if err != nil {
			return nil, err
		}
		oldProducts = task.Products
		task.Products = products
		productsChanged = true
	}

	if err := s.tasks.Update(ctx, task); err != nil {
		return nil, mapRepositoryError(err)
	}
	if servicesChanged {
		if err := s.recordCompositionHistory(ctx, task, oldServices, input); err != nil {
			return nil, err
		}
	}
	if productsChanged {
		s.recordProductChanges(ctx, task.ID, input.ActorID, oldProducts, task.Products)
	}
	if order != nil {
		if err := s.recordTaskEvent(
			ctx, order.ID, input.ActorID, "task_updated",
			fmt.Sprintf("Изменена задача «%s»", task.TaskTypeName),
		); err != nil {
			return nil, err
		}
	}
	return s.tasks.FindByID(ctx, task.ID)
}

// UpdateTaskServiceQuantity меняет количество услуги в задаче, в том числе
// после выполнения задачи или завершения заказа.
func (s *TaskManagement) UpdateTaskServiceQuantity(
	ctx context.Context,
	input UpdateTaskServiceQuantityInput,
) (*domain.Task, error) {
	if input.ActorRole != domain.RoleManager && input.ActorRole != domain.RoleAdmin &&
		input.ActorRole != domain.RoleEngineer {
		return nil, fmt.Errorf("%w: доступ к задаче запрещён", ErrForbidden)
	}
	task, err := s.tasks.FindByID(ctx, input.TaskID)
	if err != nil {
		return nil, mapRepositoryError(err)
	}
	if err := ensureTaskAccess(task, input.ActorID, input.ActorRole); err != nil {
		return nil, err
	}
	if input.ActorRole == domain.RoleEngineer &&
		(task.Status == domain.TaskStatusDone ||
			task.Status == domain.TaskStatusReturned ||
			task.Status == domain.TaskStatusRefused) {
		return nil, conflict("инженер не может изменить количество завершённой задачи")
	}
	index := -1
	for i := range task.Services {
		if task.Services[i].ID == input.TaskServiceID {
			index = i
			break
		}
	}
	if index < 0 {
		return nil, invalid("услуга задачи не найдена")
	}
	if input.Quantity < 0 || input.Quantity > maxTaskServiceQuantity {
		return nil, invalid("количество услуги должно быть от 0 до %d", maxTaskServiceQuantity)
	}
	if s.services == nil {
		return nil, fmt.Errorf("service repository is not configured")
	}
	service, err := s.services.FindByID(ctx, task.Services[index].ServiceID)
	if err != nil {
		return nil, mapRepositoryError(err)
	}

	old := task.Services[index]
	task.Services[index].Quantity = input.Quantity
	task.Services[index].UnitPrice = service.BasePrice
	task.Services[index].InitialUnitPrice = service.BasePrice
	task.Services[index].PriceAdjustedAt = nil
	task.Services[index].PriceAdjustmentComment = ""
	task.Services[index].RecalculateTotal()
	if err := s.tasks.UpdateServiceItem(ctx, &task.Services[index]); err != nil {
		return nil, mapRepositoryError(err)
	}

	reason := strings.TrimSpace(input.Reason)
	if reason == "" {
		reason = "Изменено количество услуги"
	}
	actorName := ""
	if actor, err := s.users.FindByID(ctx, input.ActorID); err == nil {
		actorName = actor.DisplayName()
	}
	history := &domain.TaskServiceHistory{
		TaskID:         task.ID,
		OldServiceID:   &old.ServiceID,
		OldServiceName: old.ServiceName,
		OldUnitPrice:   old.UnitPrice,
		NewServiceID:   &old.ServiceID,
		NewServiceName: old.ServiceName,
		NewUnitPrice:   task.Services[index].UnitPrice,
		ChangedBy:      &input.ActorID,
		ChangedByName:  actorName,
		Reason:         fmt.Sprintf("%s: %d → %d", reason, old.Quantity, input.Quantity),
	}
	if err := s.tasks.AddServiceHistory(ctx, history); err != nil {
		return nil, mapRepositoryError(err)
	}
	if task.OrderID != nil {
		if err := s.recordTaskEvent(
			ctx,
			*task.OrderID,
			input.ActorID,
			"task_updated",
			fmt.Sprintf("Изменено количество услуги «%s»", old.ServiceName),
		); err != nil {
			return nil, err
		}
	}
	return s.tasks.FindByID(ctx, task.ID)
}

// AddProduct добавляет разрешённый товар в задачу.
func (s *TaskManagement) AddProduct(
	ctx context.Context,
	input AddTaskProductInput,
) (*domain.Task, error) {
	if input.ActorRole != domain.RoleManager && input.ActorRole != domain.RoleAdmin &&
		input.ActorRole != domain.RoleEngineer {
		return nil, fmt.Errorf("%w: доступ к задаче запрещён", ErrForbidden)
	}
	if input.Quantity < 1 || input.Quantity > maxTaskServiceQuantity {
		return nil, invalid("количество товара должно быть от 1 до %d", maxTaskServiceQuantity)
	}
	task, err := s.tasks.FindByID(ctx, input.TaskID)
	if err != nil {
		return nil, mapRepositoryError(err)
	}
	if err := ensureTaskAccess(task, input.ActorID, input.ActorRole); err != nil {
		return nil, err
	}
	var order *domain.Order
	if task.OrderID != nil {
		order, err = s.orders.FindByID(ctx, *task.OrderID)
		if err != nil {
			return nil, mapRepositoryError(err)
		}
	}
	if order != nil && order.Status == domain.OrderStatusCompleted && !hasOpenTaskReturn(task) {
		return nil, conflict("нельзя изменять задачу завершённого заказа")
	}
	if task.Status == domain.TaskStatusDone || task.Status == domain.TaskStatusReturned {
		return nil, conflict("нельзя изменять выполненную или возвращённую задачу")
	}
	if task.TaskTypeID == nil {
		return nil, invalid("у задачи не задан тип")
	}
	taskType, err := s.taskTypes.FindByID(ctx, *task.TaskTypeID)
	if err != nil {
		return nil, mapRepositoryError(err)
	}
	var template *domain.TaskTypeProduct
	for index := range taskType.Products {
		item := &taskType.Products[index]
		if item.ProductID != nil && *item.ProductID == input.ProductID {
			template = item
			break
		}
	}
	if template == nil {
		return nil, invalid("товар не входит в список товаров типа задачи")
	}
	if s.products == nil {
		return nil, fmt.Errorf("product repository is not configured")
	}
	product, err := s.products.FindByID(ctx, input.ProductID)
	if err != nil {
		return nil, mapRepositoryError(err)
	}
	var item *domain.TaskProductItem
	for index := range task.Products {
		existing := &task.Products[index]
		if existing.ProductID != nil && *existing.ProductID == product.ID {
			item = existing
			break
		}
	}
	if item != nil {
		if item.Quantity+input.Quantity > maxTaskServiceQuantity {
			return nil, invalid("количество товара должно быть не больше %d", maxTaskServiceQuantity)
		}
		item.Quantity += input.Quantity
		item.TaskTypeProductID = &template.ID
		item.ProductTypeID = product.ProductTypeID
		item.ProductName = product.Name
		item.Unit = product.Unit
		item.UnitPrice = product.Price
		item.RecalculateTotal()
	} else {
		item = &domain.TaskProductItem{
			TaskID:            task.ID,
			ProductID:         &product.ID,
			TaskTypeProductID: &template.ID,
			ProductTypeID:     product.ProductTypeID,
			ProductName:       product.Name,
			Unit:              product.Unit,
			Quantity:          input.Quantity,
			UnitPrice:         product.Price,
		}
		item.RecalculateTotal()
	}
	if err := s.tasks.SaveProductItem(ctx, item); err != nil {
		return nil, mapRepositoryError(err)
	}
	if task.OrderID != nil {
		if err := s.recordTaskEvent(
			ctx,
			*task.OrderID,
			input.ActorID,
			"task_updated",
			fmt.Sprintf("В задачу добавлен товар «%s»", product.Name),
		); err != nil {
			return nil, err
		}
	}
	return s.tasks.FindByID(ctx, task.ID)
}

// RemoveService убирает услугу из задачи.
func (s *TaskManagement) RemoveService(
	ctx context.Context,
	input RemoveTaskServiceInput,
) (*domain.Task, error) {
	if input.ActorRole != domain.RoleManager && input.ActorRole != domain.RoleAdmin &&
		input.ActorRole != domain.RoleEngineer {
		return nil, fmt.Errorf("%w: доступ к задаче запрещён", ErrForbidden)
	}
	task, err := s.tasks.FindByID(ctx, input.TaskID)
	if err != nil {
		return nil, mapRepositoryError(err)
	}
	if err := ensureTaskAccess(task, input.ActorID, input.ActorRole); err != nil {
		return nil, err
	}
	if err := s.checkTaskCompositionMutable(ctx, task); err != nil {
		return nil, err
	}
	var service *domain.TaskServiceItem
	for index := range task.Services {
		if task.Services[index].ID == input.TaskServiceID {
			service = &task.Services[index]
			break
		}
	}
	if service == nil {
		return nil, invalid("услуга задачи не найдена")
	}
	if err := s.tasks.DeleteServiceItem(ctx, task.ID, service.ID); err != nil {
		return nil, mapRepositoryError(err)
	}
	if task.OrderID != nil {
		if err := s.recordTaskEvent(
			ctx,
			*task.OrderID,
			input.ActorID,
			"task_updated",
			fmt.Sprintf("Из задачи удалена услуга «%s»", service.ServiceName),
		); err != nil {
			return nil, err
		}
	}
	return s.tasks.FindByID(ctx, task.ID)
}

// UpdateProductQuantity меняет количество товара в задаче.
func (s *TaskManagement) UpdateProductQuantity(
	ctx context.Context,
	input UpdateTaskProductQuantityInput,
) (*domain.Task, error) {
	if input.ActorRole != domain.RoleManager && input.ActorRole != domain.RoleAdmin &&
		input.ActorRole != domain.RoleEngineer {
		return nil, fmt.Errorf("%w: доступ к задаче запрещён", ErrForbidden)
	}
	if input.Quantity < 0 || input.Quantity > maxTaskServiceQuantity {
		return nil, invalid("количество товара должно быть от 0 до %d", maxTaskServiceQuantity)
	}
	task, err := s.tasks.FindByID(ctx, input.TaskID)
	if err != nil {
		return nil, mapRepositoryError(err)
	}
	if err := ensureTaskAccess(task, input.ActorID, input.ActorRole); err != nil {
		return nil, err
	}
	if err := s.checkTaskCompositionMutable(ctx, task); err != nil {
		return nil, err
	}
	var product *domain.TaskProductItem
	for index := range task.Products {
		if task.Products[index].ID == input.TaskProductID {
			product = &task.Products[index]
			break
		}
	}
	if product == nil {
		return nil, invalid("товар задачи не найден")
	}
	product.Quantity = input.Quantity
	product.RecalculateTotal()
	if err := s.tasks.SaveProductItem(ctx, product); err != nil {
		return nil, mapRepositoryError(err)
	}
	if task.OrderID != nil {
		if err := s.recordTaskEvent(
			ctx,
			*task.OrderID,
			input.ActorID,
			"task_updated",
			fmt.Sprintf("Изменено количество товара «%s»", product.ProductName),
		); err != nil {
			return nil, err
		}
	}
	return s.tasks.FindByID(ctx, task.ID)
}

// RemoveProduct убирает товар из задачи.
func (s *TaskManagement) RemoveProduct(
	ctx context.Context,
	input RemoveTaskProductInput,
) (*domain.Task, error) {
	if input.ActorRole != domain.RoleManager && input.ActorRole != domain.RoleAdmin &&
		input.ActorRole != domain.RoleEngineer {
		return nil, fmt.Errorf("%w: доступ к задаче запрещён", ErrForbidden)
	}
	task, err := s.tasks.FindByID(ctx, input.TaskID)
	if err != nil {
		return nil, mapRepositoryError(err)
	}
	if err := ensureTaskAccess(task, input.ActorID, input.ActorRole); err != nil {
		return nil, err
	}
	if err := s.checkTaskCompositionMutable(ctx, task); err != nil {
		return nil, err
	}
	var product *domain.TaskProductItem
	for index := range task.Products {
		if task.Products[index].ID == input.TaskProductID {
			product = &task.Products[index]
			break
		}
	}
	if product == nil {
		return nil, invalid("товар задачи не найден")
	}
	if err := s.tasks.DeleteProductItem(ctx, task.ID, product.ID); err != nil {
		return nil, mapRepositoryError(err)
	}
	if task.OrderID != nil {
		if err := s.recordTaskEvent(
			ctx,
			*task.OrderID,
			input.ActorID,
			"task_updated",
			fmt.Sprintf("Из задачи удалён товар «%s»", product.ProductName),
		); err != nil {
			return nil, err
		}
	}
	return s.tasks.FindByID(ctx, task.ID)
}

func (s *TaskManagement) checkTaskCompositionMutable(
	ctx context.Context,
	task *domain.Task,
) error {
	if task.OrderID != nil {
		order, err := s.orders.FindByID(ctx, *task.OrderID)
		if err != nil {
			return mapRepositoryError(err)
		}
		if order.Status == domain.OrderStatusCompleted && !hasOpenTaskReturn(task) {
			return conflict("нельзя изменять задачу завершённого заказа")
		}
	}
	if task.Status == domain.TaskStatusDone || task.Status == domain.TaskStatusReturned {
		return conflict("нельзя изменять выполненную или возвращённую задачу")
	}
	return nil
}

func (s *TaskManagement) recordCompositionHistory(
	ctx context.Context,
	task *domain.Task,
	oldServices []domain.TaskServiceItem,
	input UpdateTaskCompositionInput,
) error {
	oldByGroup := make(map[uuid.UUID]domain.TaskServiceItem)
	for _, item := range oldServices {
		if item.ServiceGroupID != nil {
			oldByGroup[*item.ServiceGroupID] = item
		}
	}
	newByGroup := make(map[uuid.UUID]domain.TaskServiceItem)
	for _, item := range task.Services {
		if item.ServiceGroupID != nil {
			newByGroup[*item.ServiceGroupID] = item
		}
	}
	actorName := ""
	if actor, err := s.users.FindByID(ctx, input.ActorID); err == nil {
		actorName = actor.DisplayName()
	}
	groups := make(map[uuid.UUID]struct{})
	for id := range oldByGroup {
		groups[id] = struct{}{}
	}
	for id := range newByGroup {
		groups[id] = struct{}{}
	}
	for groupID := range groups {
		oldItem, hadOld := oldByGroup[groupID]
		newItem, hasNew := newByGroup[groupID]
		if hadOld && hasNew && oldItem.ServiceID == newItem.ServiceID {
			continue
		}
		if !hadOld && !hasNew {
			continue
		}
		history := &domain.TaskServiceHistory{
			TaskID:        task.ID,
			ChangedBy:     &input.ActorID,
			ChangedByName: actorName,
			Reason:        strings.TrimSpace(input.Reason),
		}
		if hadOld {
			history.OldServiceID = &oldItem.ServiceID
			history.OldServiceName = oldItem.ServiceName
			history.OldUnitPrice = oldItem.UnitPrice
		}
		if hasNew {
			history.NewServiceID = &newItem.ServiceID
			history.NewServiceName = newItem.ServiceName
			history.NewUnitPrice = newItem.UnitPrice
		}
		if err := s.tasks.AddServiceHistory(ctx, history); err != nil {
			return mapRepositoryError(err)
		}
	}
	return nil
}

// ChangeService заменяет услугу выбранного варианта в задаче.
func (s *TaskManagement) ChangeService(
	ctx context.Context,
	input ChangeTaskServiceInput,
) (*domain.Task, error) {
	task, err := s.tasks.FindByID(ctx, input.TaskID)
	if err != nil {
		return nil, mapRepositoryError(err)
	}
	if err := ensureTaskAccess(task, input.ActorID, input.ActorRole); err != nil {
		return nil, err
	}
	var order *domain.Order
	if task.OrderID != nil {
		order, err = s.orders.FindByID(ctx, *task.OrderID)
		if err != nil {
			return nil, mapRepositoryError(err)
		}
	}
	if order == nil && !isEditableStandaloneTask(task) {
		return nil, conflict("импортированная задача доступна только для просмотра")
	}
	if order != nil && order.Status == domain.OrderStatusCompleted && !hasOpenTaskReturn(task) {
		return nil, conflict("нельзя менять услугу в задаче завершённого заказа")
	}
	if task.Status == domain.TaskStatusDone || task.Status == domain.TaskStatusReturned {
		return nil, conflict("нельзя менять услугу выполненной или возвращённой задачи")
	}
	if task.TaskTypeID == nil {
		return nil, invalid("у задачи не задан тип")
	}
	taskType, err := s.taskTypes.FindByID(ctx, *task.TaskTypeID)
	if err != nil {
		return nil, mapRepositoryError(err)
	}
	var template *domain.TaskTypeService
	var current *domain.TaskServiceItem
	for index := range taskType.Services {
		if taskType.Services[index].ID == input.TaskTypeServiceID {
			template = &taskType.Services[index]
			break
		}
	}
	for index := range task.Services {
		if task.Services[index].TaskTypeServiceID != nil &&
			*task.Services[index].TaskTypeServiceID == input.TaskTypeServiceID {
			current = &task.Services[index]
			break
		}
	}
	if template == nil || template.GroupID == nil || current == nil {
		return nil, invalid("выбранная услуга не является вариантом группы")
	}
	newTemplate := (*domain.TaskTypeService)(nil)
	for index := range taskType.Services {
		item := &taskType.Services[index]
		if item.GroupID != nil && *item.GroupID == *template.GroupID && item.ServiceID == input.ServiceID {
			newTemplate = item
			break
		}
	}
	if newTemplate == nil {
		return nil, invalid("услуга не входит в ту же группу выбора")
	}
	service, err := s.services.FindByID(ctx, newTemplate.ServiceID)
	if err != nil {
		return nil, mapRepositoryError(err)
	}
	old := *current
	current.ServiceID = service.ID
	current.ServiceName = service.Name
	current.TaskTypeServiceID = &newTemplate.ID
	current.ServiceGroupID = newTemplate.GroupID
	current.ServiceGroupCode = groupCode(taskType, *newTemplate.GroupID)
	current.UnitPrice = service.BasePrice
	current.InitialUnitPrice = service.BasePrice
	current.Quantity = newTemplate.Quantity
	current.RecalculateTotal()
	if err := s.tasks.Update(ctx, task); err != nil {
		return nil, mapRepositoryError(err)
	}

	actorName := ""
	if actor, err := s.users.FindByID(ctx, input.ActorID); err == nil {
		actorName = actor.DisplayName()
	}
	history := &domain.TaskServiceHistory{
		TaskID:         task.ID,
		OldServiceID:   &old.ServiceID,
		OldServiceName: old.ServiceName,
		OldUnitPrice:   old.UnitPrice,
		NewServiceID:   &service.ID,
		NewServiceName: service.Name,
		NewUnitPrice:   service.BasePrice,
		ChangedBy:      &input.ActorID,
		ChangedByName:  actorName,
		Reason:         strings.TrimSpace(input.Reason),
	}
	if err := s.tasks.AddServiceHistory(ctx, history); err != nil {
		return nil, mapRepositoryError(err)
	}
	return s.tasks.FindByID(ctx, task.ID)
}

// History возвращает историю смены услуг задачи.
func (s *TaskManagement) History(
	ctx context.Context,
	actorID uuid.UUID,
	role domain.Role,
	taskID uuid.UUID,
) ([]domain.TaskServiceHistory, error) {
	if role != domain.RoleManager && role != domain.RoleAdmin {
		return nil, fmt.Errorf("%w: история доступна менеджеру и администратору", ErrForbidden)
	}
	if _, err := s.tasks.FindByID(ctx, taskID); err != nil {
		return nil, mapRepositoryError(err)
	}
	items, err := s.tasks.ListServiceHistory(ctx, taskID)
	if err != nil {
		return nil, mapRepositoryError(err)
	}
	return items, nil
}

// StatusHistory возвращает историю изменения статуса задачи.
func (s *TaskManagement) StatusHistory(
	ctx context.Context,
	actorID uuid.UUID,
	role domain.Role,
	taskID uuid.UUID,
) ([]domain.TaskStatusHistory, error) {
	if role != domain.RoleManager && role != domain.RoleAdmin {
		return nil, fmt.Errorf("%w: история доступна менеджеру и администратору", ErrForbidden)
	}
	if _, err := s.tasks.FindByID(ctx, taskID); err != nil {
		return nil, mapRepositoryError(err)
	}
	items, err := s.tasks.ListStatusHistory(ctx, taskID)
	if err != nil {
		return nil, mapRepositoryError(err)
	}
	return items, nil
}

// Delete удаляет задачу.
func (s *TaskManagement) Delete(
	ctx context.Context,
	actorID uuid.UUID,
	role domain.Role,
	taskID uuid.UUID,
) error {
	if role != domain.RoleManager && role != domain.RoleAdmin {
		return fmt.Errorf("%w: удалять задачи может менеджер или администратор", ErrForbidden)
	}
	task, err := s.tasks.FindByID(ctx, taskID)
	if err != nil {
		return mapRepositoryError(err)
	}
	var order *domain.Order
	if task.OrderID != nil {
		order, err = s.orders.FindByID(ctx, *task.OrderID)
		if err != nil {
			return mapRepositoryError(err)
		}
		if order.Status == domain.OrderStatusCompleted {
			return conflict("нельзя удалять задачи завершённого заказа")
		}
	}
	// Импортированные задачи приходят из внешней системы — их не удаляем.
	if order == nil && !isEditableStandaloneTask(task) {
		return conflict("импортированная задача доступна только для просмотра")
	}
	storagePaths := make([]string, 0)
	if s.attachments != nil {
		paths, err := s.attachments.StoragePathsForOwner(
			ctx,
			domain.AttachmentOwnerTask,
			taskID,
		)
		if err != nil {
			return err
		}
		storagePaths = append(storagePaths, paths...)
	}
	if err := s.tasks.Delete(ctx, taskID); err != nil {
		return mapRepositoryError(err)
	}
	if s.attachments != nil {
		s.attachments.RemoveStorageFiles(storagePaths)
	}
	if order != nil {
		if err := s.recordTaskEvent(
			ctx, order.ID, actorID, "task_removed",
			fmt.Sprintf("Удалена задача «%s»", task.TaskTypeName),
		); err != nil {
			return err
		}
		return syncOrderWorkStatus(ctx, s.orders, order.ID, actorID)
	}
	return nil
}

func (s *TaskManagement) recordTaskEvent(
	ctx context.Context,
	orderID, actorID uuid.UUID,
	eventType, comment string,
) error {
	order, err := s.orders.FindByID(ctx, orderID)
	if err != nil {
		return mapRepositoryError(err)
	}
	if err := s.orders.AddStatusHistory(ctx, &domain.OrderStatusHistory{
		OrderID:     orderID,
		Status:      order.Status,
		EventType:   eventType,
		Comment:     comment,
		ChangedByID: &actorID,
	}); err != nil {
		return mapRepositoryError(err)
	}
	return nil
}

func (s *TaskManagement) buildEquipment(
	ctx context.Context,
	order *domain.Order,
	taskType *domain.TaskType,
	equipmentIDs []uint64,
) ([]domain.TaskEquipment, error) {
	requirements := make(map[uint64]domain.TaskTypeEquipment, len(taskType.Equipment))
	for _, item := range taskType.Equipment {
		requirements[item.EquipmentTypeID] = item
	}
	counts := make(map[uint64]int)
	equipment := make([]domain.TaskEquipment, 0, len(equipmentIDs))
	seen := make(map[uint64]struct{}, len(equipmentIDs))
	for _, equipmentID := range equipmentIDs {
		if _, exists := seen[equipmentID]; exists {
			return nil, invalid("оборудование указано дважды")
		}
		seen[equipmentID] = struct{}{}
		item, err := s.clientEquipment.FindByID(ctx, equipmentID)
		if err != nil {
			return nil, mapRepositoryError(err)
		}
		if order.ClientID != nil && item.ClientID != nil && *item.ClientID != *order.ClientID {
			return nil, invalid("оборудование принадлежит другому клиенту")
		}
		if item.Equipment == nil {
			return nil, invalid("у оборудования не указан тип")
		}
		counts[item.Equipment.TypeID]++
		active, err := s.tasks.CountActiveOrdersForEquipment(ctx, equipmentID, order.ID)
		if err != nil {
			return nil, mapRepositoryError(err)
		}
		if active > 0 {
			return nil, conflict("оборудование уже используется в другом активном заказе")
		}
		equipment = append(equipment, domain.TaskEquipment{
			ClientEquipmentID: &item.ID,
			EquipmentName:     item.Name,
			EquipmentBarcode:  item.Barcode,
		})
	}
	for typeID, requirement := range requirements {
		count := counts[typeID]
		if count < requirement.MinQuantity || count > requirement.MaxQuantity {
			typeName := fmt.Sprintf("%d", typeID)
			if requirement.EquipmentType != nil && requirement.EquipmentType.Name != "" {
				typeName = requirement.EquipmentType.Name
			}
			return nil, invalid(
				"оборудование типа «%s»: требуется от %d до %d, выбрано %d",
				typeName, requirement.MinQuantity, requirement.MaxQuantity, count,
			)
		}
	}
	return equipment, nil
}

func (s *TaskManagement) buildServices(
	ctx context.Context,
	taskType *domain.TaskType,
	selections []TaskServiceSelection,
) ([]domain.TaskServiceItem, error) {
	selected := make(map[uuid.UUID]TaskServiceSelection, len(selections))
	freeServiceIDs := make(map[uuid.UUID]struct{})
	freeSelections := make(map[uuid.UUID]TaskServiceSelection)
	freeServices := make([]uuid.UUID, 0)
	for _, selection := range selections {
		if selection.TaskTypeServiceID == nil {
			if selection.ServiceID == uuid.Nil {
				return nil, invalid("не выбрана услуга")
			}
			if len(taskType.Services) > 0 {
				return nil, invalid("услуга должна быть выбрана из вариантов типа задачи")
			}
			if _, exists := freeServiceIDs[selection.ServiceID]; exists {
				return nil, invalid("услуга выбрана дважды")
			}
			freeServiceIDs[selection.ServiceID] = struct{}{}
			freeSelections[selection.ServiceID] = selection
			freeServices = append(freeServices, selection.ServiceID)
			continue
		}
		if _, exists := selected[*selection.TaskTypeServiceID]; exists {
			return nil, invalid("строка услуги выбрана дважды")
		}
		selected[*selection.TaskTypeServiceID] = selection
	}

	groupSelections := make(map[uuid.UUID]int)
	groupHasServices := make(map[uuid.UUID]bool)
	for _, template := range taskType.Services {
		if template.GroupID != nil {
			groupHasServices[*template.GroupID] = true
		}
	}
	items := make([]domain.TaskServiceItem, 0, len(taskType.Services))
	for _, template := range taskType.Services {
		if template.GroupID == nil {
			if template.Service == nil {
				return nil, invalid("услуга шаблона не найдена")
			}
			quantity := template.Quantity
			var options map[string]string
			if selection, ok := selected[template.ID]; ok {
				quantity = selection.Quantity
				options = selection.Options
			}
			quantity, err := normalizeTaskServiceQuantity(quantity, template.Quantity)
			if err != nil {
				return nil, err
			}
			selectedOptions, unitPrice, err := buildSelectedOptions(
				template.Service,
				bindServiceQuantityOptions(template.Service, options, quantity),
			)
			if err != nil {
				return nil, err
			}
			item := domain.TaskServiceItem{
				TaskTypeServiceID: &template.ID,
				ServiceID:         template.ServiceID,
				ServiceName:       template.Service.Name,
				Options:           selectedOptions,
				Quantity:          quantity,
				UnitPrice:         unitPrice,
				InitialUnitPrice:  unitPrice,
			}
			item.RecalculateTotal()
			items = append(items, item)
			continue
		}
		selection, ok := selected[template.ID]
		if !ok {
			continue
		}
		groupSelections[*template.GroupID]++
		if selection.ServiceID != template.ServiceID {
			return nil, invalid("выбранная услуга не соответствует строке шаблона")
		}
		if template.Service == nil {
			return nil, invalid("услуга шаблона не найдена")
		}
		quantity, err := normalizeTaskServiceQuantity(selection.Quantity, template.Quantity)
		if err != nil {
			return nil, err
		}
		selectedOptions, unitPrice, err := buildSelectedOptions(
			template.Service,
			bindServiceQuantityOptions(template.Service, selection.Options, quantity),
		)
		if err != nil {
			return nil, err
		}
		code := ""
		for _, group := range taskType.ServiceGroups {
			if group.ID == *template.GroupID {
				code = group.Code
				break
			}
		}
		item := domain.TaskServiceItem{
			TaskTypeServiceID: &template.ID,
			ServiceID:         template.ServiceID,
			ServiceGroupID:    template.GroupID,
			ServiceGroupCode:  code,
			ServiceName:       template.Service.Name,
			Options:           selectedOptions,
			Quantity:          quantity,
			UnitPrice:         unitPrice,
			InitialUnitPrice:  unitPrice,
		}
		item.RecalculateTotal()
		items = append(items, item)
	}
	for _, group := range taskType.ServiceGroups {
		if !groupHasServices[group.ID] {
			continue
		}
		count := groupSelections[group.ID]
		if count < group.MinSelect || count > group.MaxSelect {
			return nil, invalid("группа услуг %q: выбрано %d, требуется от %d до %d",
				group.Name, count, group.MinSelect, group.MaxSelect)
		}
	}
	for _, serviceID := range freeServices {
		service, err := s.services.FindByID(ctx, serviceID)
		if errors.Is(err, repository.ErrNotFound) {
			return nil, invalid("услуга не найдена")
		}
		if err != nil {
			return nil, mapRepositoryError(err)
		}
		if !service.IsActive {
			return nil, invalid("услуга %q недоступна", service.Name)
		}
		quantity, err := normalizeTaskServiceQuantity(
			freeSelections[serviceID].Quantity,
			1,
		)
		if err != nil {
			return nil, err
		}
		selectedOptions, unitPrice, err := buildSelectedOptions(
			service,
			bindServiceQuantityOptions(service, freeSelections[serviceID].Options, quantity),
		)
		if err != nil {
			return nil, err
		}
		item := domain.TaskServiceItem{
			ServiceID:        service.ID,
			ServiceName:      service.Name,
			Options:          selectedOptions,
			Quantity:         quantity,
			UnitPrice:        unitPrice,
			InitialUnitPrice: unitPrice,
		}
		item.RecalculateTotal()
		items = append(items, item)
	}
	for id := range selected {
		found := false
		for _, template := range taskType.Services {
			if template.ID == id {
				found = true
				break
			}
		}
		if !found {
			return nil, invalid("выбрана услуга, которой нет в шаблоне")
		}
	}
	return items, nil
}

const maxTaskServiceQuantity = 100000

func normalizeTaskServiceQuantity(quantity, fallback int) (int, error) {
	if quantity == 0 {
		quantity = fallback
	}
	if quantity < 1 || quantity > maxTaskServiceQuantity {
		return 0, invalid("количество услуги должно быть от 1 до %d", maxTaskServiceQuantity)
	}
	return quantity, nil
}

func (s *TaskManagement) buildProducts(
	ctx context.Context,
	taskType *domain.TaskType,
	selections []TaskProductSelection,
) ([]domain.TaskProductItem, error) {
	selected := make(map[uuid.UUID]TaskProductSelection, len(selections))
	for _, selection := range selections {
		if _, exists := selected[selection.TaskTypeProductID]; exists {
			return nil, invalid("строка товара выбрана дважды")
		}
		selected[selection.TaskTypeProductID] = selection
	}
	hasSpecificProducts := false
	for _, template := range taskType.Products {
		if template.ProductID != nil {
			hasSpecificProducts = true
			break
		}
	}
	items := make([]domain.TaskProductItem, 0, len(taskType.Products))
	for _, template := range taskType.Products {
		if hasSpecificProducts && template.ProductID == nil {
			continue
		}
		selection, ok := selected[template.ID]
		if !ok {
			if template.Required {
				return nil, invalid("не выбран товар для группы %q", productTypeName(template))
			}
			continue
		}
		if template.ProductID != nil {
			if selection.ProductID != *template.ProductID {
				return nil, invalid("товар не входит в список товаров типа задачи")
			}
		}
		product, err := s.products.FindByID(ctx, selection.ProductID)
		if err != nil {
			return nil, mapRepositoryError(err)
		}
		allowAnyType := template.ProductType != nil && template.ProductType.Code == "other"
		if template.ProductID == nil && !allowAnyType &&
			(product.ProductTypeID == nil || *product.ProductTypeID != template.ProductTypeID) {
			return nil, invalid("товар %q не принадлежит нужной группе", product.Name)
		}
		item := domain.TaskProductItem{
			TaskTypeProductID: &template.ID,
			ProductID:         &product.ID,
			ProductTypeID:     product.ProductTypeID,
			ProductName:       product.Name,
			Unit:              product.Unit,
			Quantity:          template.Quantity,
			UnitPrice:         product.Price,
		}
		if selection.Quantity > 0 {
			item.Quantity = selection.Quantity
		}
		if item.Quantity < 1 || item.Quantity > maxTaskServiceQuantity {
			return nil, invalid("количество товара должно быть от 1 до %d", maxTaskServiceQuantity)
		}
		item.RecalculateTotal()
		items = append(items, item)
	}
	for id := range selected {
		found := false
		for _, template := range taskType.Products {
			if template.ID == id {
				if hasSpecificProducts && template.ProductID == nil {
					return nil, invalid("товар не входит в список товаров типа задачи")
				}
				found = true
				break
			}
		}
		if !found {
			return nil, invalid("выбран товар, которого нет в шаблоне")
		}
	}
	return items, nil
}

func (s *TaskManagement) ensureEngineer(ctx context.Context, engineerID uuid.UUID) error {
	engineer, err := s.users.FindByID(ctx, engineerID)
	if err != nil {
		return mapRepositoryError(err)
	}
	if engineer.Role != domain.RoleEngineer || !engineer.IsActive {
		return invalid("пользователь не является активным инженером")
	}
	return nil
}

func hasOpenTaskReturn(task *domain.Task) bool {
	if task == nil || len(task.Returns) == 0 {
		return false
	}
	return !task.Returns[0].Final
}

func isEditableStandaloneTask(task *domain.Task) bool {
	return task != nil && task.OrderID == nil && task.ExternalID == "" && task.TaskTypeID != nil
}

func ensureTaskAccess(task *domain.Task, actorID uuid.UUID, role domain.Role) error {
	switch role {
	case domain.RoleManager, domain.RoleAdmin:
		return nil
	case domain.RoleEngineer:
		if task.EngineerID == nil || *task.EngineerID != actorID {
			return fmt.Errorf("%w: задача назначена другому инженеру", ErrForbidden)
		}
		return nil
	default:
		return fmt.Errorf("%w: доступ к задаче запрещён", ErrForbidden)
	}
}

func groupCode(taskType *domain.TaskType, groupID uuid.UUID) string {
	for _, group := range taskType.ServiceGroups {
		if group.ID == groupID {
			return group.Code
		}
	}
	return ""
}

func taskValue(task *domain.Task) float64 {
	var total float64
	for _, service := range task.Services {
		total += service.TotalPrice
	}
	for _, product := range task.Products {
		if isTonerTaskProduct(product) {
			continue
		}
		total += product.TotalPrice
	}
	return total
}

func isTonerTaskProduct(product domain.TaskProductItem) bool {
	return product.ProductType != nil && product.ProductType.Code == "toner"
}

func productTypeName(template domain.TaskTypeProduct) string {
	if template.ProductType != nil {
		return template.ProductType.Name
	}
	return fmt.Sprintf("%d", template.ProductTypeID)
}
