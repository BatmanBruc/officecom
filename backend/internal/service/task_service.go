package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"officecom/backend/internal/domain"
	"officecom/backend/internal/repository"
)

// TaskServiceSelection — выбор варианта услуги из группы типа задачи.
type TaskServiceSelection struct {
	TaskTypeServiceID uuid.UUID
	ServiceID         uuid.UUID
}

// TaskProductSelection — выбор конкретного товара для группы товаров типа.
type TaskProductSelection struct {
	TaskTypeProductID uuid.UUID
	ProductID         uuid.UUID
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
}

// UpdateTaskInput — изменение статуса и исполнителя задачи.
type UpdateTaskInput struct {
	ActorID   uuid.UUID
	ActorRole domain.Role
	TaskID    uuid.UUID

	EngineerID    *uuid.UUID
	ClearEngineer bool
	Status        *domain.TaskStatus
	WorkDone      *string
	WaitingReason *string
	Comment       *string
	DueDate       *time.Time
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

// TaskManagement — бизнес-логика задач.
type TaskManagement struct {
	tasks           repository.TaskRepository
	orders          repository.OrderRepository
	services        repository.ServiceRepository
	products        repository.ProductRepository
	users           repository.UserRepository
	clientEquipment repository.ClientEquipmentRepository
	taskTypes       repository.TaskTypeRepository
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
			OrderID: task.OrderID,
			Name:    name,
			Barcode: item.EquipmentBarcode,
		}); err != nil {
			return nil, mapRepositoryError(err)
		}
	}
	if err := s.recordTaskEvent(
		ctx, task.OrderID, input.ActorID, "task_added",
		fmt.Sprintf("Добавлена задача «%s»", task.TaskTypeName),
	); err != nil {
		return nil, err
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
	if order.Status == domain.OrderStatusCompleted || order.Status == domain.OrderStatusCanceled {
		return nil, conflict("нельзя добавлять задачи в завершённый или отменённый заказ")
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
	services, err := s.buildServices(taskType, input.ServiceSelections)
	if err != nil {
		return nil, err
	}
	products, err := s.buildProducts(ctx, taskType, input.ProductSelections)
	if err != nil {
		return nil, err
	}

	task := &domain.Task{
		ID:            uuid.New(),
		OrderID:       order.ID,
		TaskTypeID:    &taskType.ID,
		TaskTypeName:  taskType.Name,
		EngineerID:    input.EngineerID,
		Status:        domain.TaskStatusNew,
		ClientComment: strings.TrimSpace(input.Comment),
		DueDate:       input.DueDate,
		Equipment:     equipment,
		Services:      services,
		Products:      products,
	}
	if input.EngineerID != nil {
		task.Status = domain.TaskStatusAssigned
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
		filter.EngineerID = &actorID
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
		return nil, err
	}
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
	if task.Status == domain.TaskStatusDone || task.Status == domain.TaskStatusCanceled {
		return nil, conflict("нельзя изменять завершённую или отменённую задачу")
	}
	oldStatus := task.Status
	oldWaitingReason := task.WaitingReason
	if input.ClearEngineer {
		if input.ActorRole != domain.RoleManager && input.ActorRole != domain.RoleAdmin {
			return nil, fmt.Errorf("%w: снимать исполнителя может менеджер", ErrForbidden)
		}
		task.EngineerID = nil
		if task.Status == domain.TaskStatusAssigned {
			task.Status = domain.TaskStatusNew
		}
	} else if input.EngineerID != nil {
		if input.ActorRole != domain.RoleManager && input.ActorRole != domain.RoleAdmin {
			return nil, fmt.Errorf("%w: назначать исполнителя может менеджер", ErrForbidden)
		}
		if err := s.ensureEngineer(ctx, *input.EngineerID); err != nil {
			return nil, err
		}
		task.EngineerID = input.EngineerID
		if task.Status == domain.TaskStatusNew {
			task.Status = domain.TaskStatusAssigned
		}
	}
	if input.Status != nil {
		if !input.Status.Valid() {
			return nil, invalid("неизвестный статус задачи")
		}
		if input.ActorRole == domain.RoleEngineer &&
			*input.Status != domain.TaskStatusInProgress &&
			*input.Status != domain.TaskStatusWaiting &&
			*input.Status != domain.TaskStatusDone {
			return nil, fmt.Errorf("%w: инженер может перевести задачу в работу, ожидание или выполнить", ErrForbidden)
		}
		task.Status = *input.Status
	}
	if input.WaitingReason != nil {
		reason := strings.TrimSpace(*input.WaitingReason)
		if len(reason) > maxCommentLength {
			return nil, invalid("причина ожидания слишком длинная")
		}
		task.WaitingReason = reason
	}
	if task.Status == domain.TaskStatusWaiting && strings.TrimSpace(task.WaitingReason) == "" {
		return nil, invalid("для статуса ожидания укажите причину")
	}
	if task.Status != domain.TaskStatusWaiting {
		task.WaitingReason = ""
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
	if task.Status == domain.TaskStatusDone {
		if strings.TrimSpace(task.WorkDone) == "" {
			return nil, invalid("для завершения задачи заполните, что сделано")
		}
		task.CompletedAt = &now
	} else {
		task.CompletedAt = nil
	}
	if err := s.tasks.Update(ctx, task); err != nil {
		return nil, mapRepositoryError(err)
	}
	if oldStatus != task.Status || oldWaitingReason != task.WaitingReason {
		actorName := ""
		if actor, err := s.users.FindByID(ctx, input.ActorID); err == nil {
			actorName = actor.DisplayName()
		}
		history := &domain.TaskStatusHistory{
			TaskID:           task.ID,
			OldStatus:        oldStatus,
			NewStatus:        task.Status,
			OldWaitingReason: oldWaitingReason,
			NewWaitingReason: task.WaitingReason,
			ChangedBy:        &input.ActorID,
			ChangedByName:    actorName,
		}
		if err := s.tasks.AddStatusHistory(ctx, history); err != nil {
			return nil, mapRepositoryError(err)
		}
	}
	return s.tasks.FindByID(ctx, task.ID)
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
	if task.Status == domain.TaskStatusDone || task.Status == domain.TaskStatusCanceled {
		return nil, conflict("нельзя изменять завершённую или отменённую задачу")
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
		services, err := s.buildServices(taskType, *input.Services)
		if err != nil {
			return nil, err
		}
		oldServices = task.Services
		task.Services = services
		servicesChanged = true
	}
	if input.Products != nil {
		products, err := s.buildProducts(ctx, taskType, *input.Products)
		if err != nil {
			return nil, err
		}
		task.Products = products
	}

	if err := s.tasks.Update(ctx, task); err != nil {
		return nil, mapRepositoryError(err)
	}
	if servicesChanged {
		if err := s.recordCompositionHistory(ctx, task, oldServices, input); err != nil {
			return nil, err
		}
	}
	if err := s.recordTaskEvent(
		ctx, task.OrderID, input.ActorID, "task_updated",
		fmt.Sprintf("Изменена задача «%s»", task.TaskTypeName),
	); err != nil {
		return nil, err
	}
	return s.tasks.FindByID(ctx, task.ID)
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
	if task.Status == domain.TaskStatusDone || task.Status == domain.TaskStatusCanceled {
		return nil, conflict("нельзя менять услугу завершённой или отменённой задачи")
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
	if err := s.tasks.Delete(ctx, taskID); err != nil {
		return mapRepositoryError(err)
	}
	return s.recordTaskEvent(
		ctx, task.OrderID, actorID, "task_removed",
		fmt.Sprintf("Удалена задача «%s»", task.TaskTypeName),
	)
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
		if _, ok := requirements[item.Equipment.TypeID]; !ok {
			return nil, invalid("тип оборудования не предусмотрен типом задачи")
		}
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
			return nil, invalid(
				"оборудование типа %q: требуется от %d до %d, выбрано %d",
				typeID, requirement.MinQuantity, requirement.MaxQuantity, count,
			)
		}
	}
	return equipment, nil
}

func (s *TaskManagement) buildServices(
	taskType *domain.TaskType,
	selections []TaskServiceSelection,
) ([]domain.TaskServiceItem, error) {
	selected := make(map[uuid.UUID]TaskServiceSelection, len(selections))
	for _, selection := range selections {
		if _, exists := selected[selection.TaskTypeServiceID]; exists {
			return nil, invalid("строка услуги выбрана дважды")
		}
		selected[selection.TaskTypeServiceID] = selection
	}

	groupSelections := make(map[uuid.UUID]int)
	items := make([]domain.TaskServiceItem, 0, len(taskType.Services))
	for _, template := range taskType.Services {
		if template.GroupID == nil {
			if template.Service == nil {
				return nil, invalid("услуга шаблона не найдена")
			}
			item := domain.TaskServiceItem{
				TaskTypeServiceID: &template.ID,
				ServiceID:         template.ServiceID,
				ServiceName:       template.Service.Name,
				Quantity:          template.Quantity,
				UnitPrice:         template.Service.BasePrice,
				InitialUnitPrice:  template.Service.BasePrice,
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
			Quantity:          template.Quantity,
			UnitPrice:         template.Service.BasePrice,
			InitialUnitPrice:  template.Service.BasePrice,
		}
		item.RecalculateTotal()
		items = append(items, item)
	}
	for _, group := range taskType.ServiceGroups {
		count := groupSelections[group.ID]
		if count < group.MinSelect || count > group.MaxSelect {
			return nil, invalid("группа услуг %q: выбрано %d, требуется от %d до %d",
				group.Name, count, group.MinSelect, group.MaxSelect)
		}
	}
	for id := range selected {
		found := false
		for _, template := range taskType.Services {
			if template.ID == id && template.GroupID != nil {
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
	items := make([]domain.TaskProductItem, 0, len(taskType.Products))
	for _, template := range taskType.Products {
		selection, ok := selected[template.ID]
		if !ok {
			if template.Required {
				return nil, invalid("не выбран товар для группы %q", productTypeName(template))
			}
			continue
		}
		product, err := s.products.FindByID(ctx, selection.ProductID)
		if err != nil {
			return nil, mapRepositoryError(err)
		}
		if product.ProductTypeID == nil || *product.ProductTypeID != template.ProductTypeID {
			return nil, invalid("товар %q не принадлежит нужной группе", product.Name)
		}
		item := domain.TaskProductItem{
			TaskTypeProductID: &template.ID,
			ProductID:         &product.ID,
			ProductTypeID:     product.ProductTypeID,
			ProductName:       product.Name,
			Quantity:          template.Quantity,
			UnitPrice:         product.Price,
		}
		item.RecalculateTotal()
		items = append(items, item)
	}
	for id := range selected {
		found := false
		for _, template := range taskType.Products {
			if template.ID == id {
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

func productTypeName(template domain.TaskTypeProduct) string {
	if template.ProductType != nil {
		return template.ProductType.Name
	}
	return fmt.Sprintf("%d", template.ProductTypeID)
}
