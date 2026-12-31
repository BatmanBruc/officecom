package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"officecom/backend/internal/domain"
	"officecom/backend/internal/repository"
)

const (
	refillServiceSlug    = "cartridge-refill"
	tonerProductTypeCode = "toner"
	otherProductTypeCode = "other"
	scanStartCooldown    = 10 * time.Second
)

// ScanTaskInput — событие сканирования штрихкода в задаче.
type ScanTaskInput struct {
	ActorID   uuid.UUID
	ActorRole domain.Role
	TaskID    uuid.UUID
	Barcode   string
}

// TaskScanResult — результат события для интерфейса.
type TaskScanResult struct {
	Task    *domain.Task `json:"task"`
	Action  string       `json:"action"`
	Message string       `json:"message"`
}

// Scan обрабатывает штрихкод в контексте задачи: картридж, тонер или
// комплектующую. Вся логика переходов выполняется на сервере.
func (s *TaskManagement) Scan(ctx context.Context, input ScanTaskInput) (*TaskScanResult, error) {
	barcode := strings.TrimSpace(input.Barcode)
	if barcode == "" {
		return nil, invalid("штрихкод не указан")
	}

	task, err := s.tasks.FindByID(ctx, input.TaskID)
	if err != nil {
		return nil, mapRepositoryError(err)
	}
	if err := scanTaskAccess(task, input.ActorID, input.ActorRole); err != nil {
		return nil, err
	}
	if task.OrderID == nil && !isEditableStandaloneTask(task) {
		return nil, conflict("импортированная задача доступна только для просмотра")
	}

	var order *domain.Order
	if task.OrderID != nil {
		order, err = s.orders.FindByID(ctx, *task.OrderID)
		if err != nil {
			return nil, mapRepositoryError(err)
		}
	}
	if order != nil && order.Status == domain.OrderStatusCompleted {
		if !hasOpenTaskReturn(task) ||
			(task.Status != domain.TaskStatusReturned && task.Status != domain.TaskStatusInProgress) {
			return nil, conflict("нельзя изменять задачу завершённого заказа")
		}
	}
	if task.Status == domain.TaskStatusDone || task.Status == domain.TaskStatusRefused {
		return nil, conflict("задача уже завершена")
	}

	matched, err := s.taskEquipmentMatches(ctx, task, barcode)
	if err != nil {
		return nil, err
	}
	if matched {
		return s.scanTaskCartridge(ctx, task, input)
	}
	return s.scanTaskProduct(ctx, task, input, barcode)
}

func scanTaskAccess(task *domain.Task, actorID uuid.UUID, role domain.Role) error {
	switch role {
	case domain.RoleManager, domain.RoleAdmin:
		return nil
	case domain.RoleEngineer:
		if task.EngineerID != nil && *task.EngineerID != actorID {
			return fmt.Errorf("%w: задача назначена другому инженеру", ErrForbidden)
		}
		return nil
	default:
		return fmt.Errorf("%w: доступ к задаче запрещён", ErrForbidden)
	}
}

func (s *TaskManagement) taskEquipmentMatches(
	ctx context.Context,
	task *domain.Task,
	barcode string,
) (bool, error) {
	for _, item := range task.Equipment {
		if strings.EqualFold(strings.TrimSpace(item.EquipmentBarcode), barcode) {
			return true, nil
		}
		if item.ClientEquipmentID == nil {
			continue
		}
		equipment, err := s.clientEquipment.FindByID(ctx, *item.ClientEquipmentID)
		if err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				continue
			}
			return false, mapRepositoryError(err)
		}
		if strings.EqualFold(strings.TrimSpace(equipment.Barcode), barcode) {
			return true, nil
		}
		if equipment.Equipment != nil && equipment.Equipment.Barcode != nil &&
			strings.EqualFold(strings.TrimSpace(*equipment.Equipment.Barcode), barcode) {
			return true, nil
		}
	}
	return false, nil
}

func (s *TaskManagement) scanTaskCartridge(
	ctx context.Context,
	task *domain.Task,
	input ScanTaskInput,
) (*TaskScanResult, error) {
	if task.Status == domain.TaskStatusInProgress {
		if task.RefillStartedAt != nil && task.RefillFinishedAt == nil {
			return nil, conflict("сначала завершите заправку: отсканируйте тонер ещё раз")
		}
		if task.WorkStartedAt != nil && time.Since(*task.WorkStartedAt) < scanStartCooldown {
			return nil, conflict("повторное сканирование для завершения доступно через 10 секунд после начала работы")
		}
		workDone := s.scanCompletionText(ctx, task)
		status := domain.TaskStatusDone
		updated, err := s.Update(ctx, UpdateTaskInput{
			ActorID:   input.ActorID,
			ActorRole: input.ActorRole,
			TaskID:    task.ID,
			Status:    &status,
			WorkDone:  &workDone,
		})
		if err != nil {
			return nil, err
		}
		return &TaskScanResult{
			Task:    updated,
			Action:  "task_completed",
			Message: fmt.Sprintf("Задача «%s» выполнена", task.TaskTypeName),
		}, nil
	}

	if task.EngineerID == nil {
		if input.ActorRole != domain.RoleEngineer {
			return nil, invalid("назначьте инженера на задачу")
		}
		if err := s.ensureEngineer(ctx, input.ActorID); err != nil {
			return nil, err
		}
		claimed, err := s.Claim(ctx, input.ActorID, input.ActorRole, task.ID)
		if err != nil {
			return nil, err
		}
		return &TaskScanResult{
			Task:    claimed,
			Action:  "task_started",
			Message: "Задача взята в работу",
		}, nil
	}

	status := domain.TaskStatusInProgress
	updated, err := s.Update(ctx, UpdateTaskInput{
		ActorID:   input.ActorID,
		ActorRole: input.ActorRole,
		TaskID:    task.ID,
		Status:    &status,
	})
	if err != nil {
		return nil, err
	}
	return &TaskScanResult{
		Task:    updated,
		Action:  "task_started",
		Message: "Работа над задачей начата",
	}, nil
}

func (s *TaskManagement) scanTaskProduct(
	ctx context.Context,
	task *domain.Task,
	input ScanTaskInput,
	barcode string,
) (*TaskScanResult, error) {
	if task.Status != domain.TaskStatusInProgress {
		return nil, conflict("сначала отсканируйте картридж и начните работу")
	}
	if s.products == nil || s.taskTypes == nil {
		return nil, fmt.Errorf("task repositories are not configured")
	}

	product, err := s.products.FindByAnyBarcode(ctx, barcode)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, invalid("товар со штрихкодом %q не найден", barcode)
		}
		return nil, mapRepositoryError(err)
	}
	if task.TaskTypeID == nil {
		return nil, invalid("у задачи не задан тип")
	}
	taskType, err := s.taskTypes.FindByID(ctx, *task.TaskTypeID)
	if err != nil {
		return nil, mapRepositoryError(err)
	}
	template, found := taskProductTemplate(taskType, product.ProductTypeID)
	refillTemplate, err := s.findRefillTemplate(ctx, taskType)
	if err != nil {
		return nil, err
	}
	if taskType.Code != "ordinary" && refillTemplate != nil && isTonerProduct(product, template) {
		return s.scanToner(ctx, task, taskType, refillTemplate, template, product, input)
	}
	if !found {
		template, found = taskProductTemplateByCode(taskType, otherProductTypeCode)
	}
	if !found {
		return nil, invalid("товар «%s» не предусмотрен типом задачи", product.Name)
	}
	return s.toggleTaskProduct(ctx, task, taskType, template, input, product)
}

func (s *TaskManagement) scanToner(
	ctx context.Context,
	task *domain.Task,
	taskType *domain.TaskType,
	refillTemplate *domain.TaskTypeService,
	productTemplate *domain.TaskTypeProduct,
	product *domain.Product,
	input ScanTaskInput,
) (*TaskScanResult, error) {
	now := time.Now().UTC()
	if task.RefillStartedAt != nil && task.RefillFinishedAt == nil {
		task.RefillFinishedAt = &now
		if err := s.tasks.Update(ctx, task); err != nil {
			return nil, mapRepositoryError(err)
		}
		updated, err := s.tasks.FindByID(ctx, task.ID)
		if err != nil {
			return nil, mapRepositoryError(err)
		}
		s.recordWorkflowEvent(ctx, task.ID, input.ActorID, "refill_finished", "Заправка завершена")
		return &TaskScanResult{
			Task:    updated,
			Action:  "refill_finished",
			Message: "Заправка завершена",
		}, nil
	}
	if refillTemplate == nil || refillTemplate.GroupID == nil {
		return nil, invalid("в типе задачи не настроена услуга заправки")
	}

	current := serviceItemInGroup(task, *refillTemplate.GroupID)
	if current == nil {
		return nil, invalid("в задаче не выбрана услуга для заправки")
	}
	changedTask := task
	if current.ServiceID != refillTemplate.ServiceID {
		if current.TaskTypeServiceID == nil {
			return nil, invalid("в задаче не задан вариант услуги")
		}
		changed, err := s.ChangeService(ctx, ChangeTaskServiceInput{
			ActorID:           input.ActorID,
			ActorRole:         input.ActorRole,
			TaskID:            task.ID,
			TaskTypeServiceID: *current.TaskTypeServiceID,
			ServiceID:         refillTemplate.ServiceID,
			Reason:            "Скан тонера",
		})
		if err != nil {
			return nil, err
		}
		changedTask = changed
	}

	now = time.Now().UTC()
	if changedTask.WorkStartedAt == nil {
		changedTask.WorkStartedAt = &now
	}
	changedTask.RefillStartedAt = &now
	changedTask.RefillFinishedAt = nil
	addTonerProductToTask(changedTask, productTemplate, product)
	if err := s.tasks.Update(ctx, changedTask); err != nil {
		return nil, mapRepositoryError(err)
	}
	updated, err := s.tasks.FindByID(ctx, task.ID)
	if err != nil {
		return nil, mapRepositoryError(err)
	}
	s.recordWorkflowEvent(
		ctx,
		task.ID,
		input.ActorID,
		"refill_started",
		fmt.Sprintf("Заправка начата: %s", product.Name),
	)
	return &TaskScanResult{
		Task:    updated,
		Action:  "refill_started",
		Message: "Заправка начата",
	}, nil
}

func addTonerProductToTask(
	task *domain.Task,
	template *domain.TaskTypeProduct,
	product *domain.Product,
) {
	if task == nil || product == nil {
		return
	}
	var taskTypeProductID *uuid.UUID
	if template != nil {
		id := template.ID
		taskTypeProductID = &id
	}
	tonerItem := domain.TaskProductItem{
		TaskTypeProductID: taskTypeProductID,
		ProductID:         &product.ID,
		ProductTypeID:     product.ProductTypeID,
		ProductName:       product.Name,
		Unit:              product.Unit,
		Quantity:          1,
	}
	tonerItem.RecalculateTotal()

	products := make([]domain.TaskProductItem, 0, len(task.Products)+1)
	replaced := false
	for _, item := range task.Products {
		matches := false
		if template != nil {
			if item.TaskTypeProductID != nil && *item.TaskTypeProductID == template.ID {
				matches = true
			}
			if !matches &&
				item.TaskTypeProductID == nil &&
				item.ProductTypeID != nil &&
				*item.ProductTypeID == template.ProductTypeID {
				matches = true
			}
		} else if product.ProductTypeID != nil &&
			item.ProductTypeID != nil &&
			*item.ProductTypeID == *product.ProductTypeID {
			matches = true
		}
		if matches {
			if !replaced {
				products = append(products, tonerItem)
				replaced = true
			}
			continue
		}
		products = append(products, item)
	}
	if !replaced {
		products = append(products, tonerItem)
	}
	task.Products = products
}

func (s *TaskManagement) toggleTaskProduct(
	ctx context.Context,
	task *domain.Task,
	taskType *domain.TaskType,
	template *domain.TaskTypeProduct,
	input ScanTaskInput,
	product *domain.Product,
) (*TaskScanResult, error) {
	selections := make([]TaskProductSelection, 0, len(task.Products)+1)
	removed := false
	replaced := false
	for _, item := range task.Products {
		if item.ProductID == nil {
			continue
		}
		groupID := item.TaskTypeProductID
		if groupID == nil && item.ProductTypeID != nil {
			for index := range taskType.Products {
				if taskType.Products[index].ProductTypeID == *item.ProductTypeID {
					id := taskType.Products[index].ID
					groupID = &id
					break
				}
			}
		}
		if groupID == nil {
			continue
		}
		if *groupID == template.ID {
			if *item.ProductID == product.ID {
				removed = true
				continue
			}
			if replaced {
				continue
			}
			selections = append(selections, TaskProductSelection{
				TaskTypeProductID: template.ID,
				ProductID:         product.ID,
			})
			replaced = true
			continue
		}
		selections = append(selections, TaskProductSelection{
			TaskTypeProductID: *groupID,
			ProductID:         *item.ProductID,
		})
	}
	if !removed && !replaced {
		selections = append(selections, TaskProductSelection{
			TaskTypeProductID: template.ID,
			ProductID:         product.ID,
		})
	}

	updated, err := s.UpdateComposition(ctx, UpdateTaskCompositionInput{
		ActorID:   input.ActorID,
		ActorRole: input.ActorRole,
		TaskID:    task.ID,
		Products:  &selections,
		Reason:    "Скан товара",
	})
	if err != nil {
		return nil, err
	}
	action := "product_added"
	message := fmt.Sprintf("Товар «%s» добавлен в задачу", product.Name)
	if removed {
		action = "product_removed"
		message = fmt.Sprintf("Товар «%s» удалён из задачи", product.Name)
	}
	return &TaskScanResult{Task: updated, Action: action, Message: message}, nil
}

func (s *TaskManagement) findRefillTemplate(
	ctx context.Context,
	taskType *domain.TaskType,
) (*domain.TaskTypeService, error) {
	for index := range taskType.Services {
		template := &taskType.Services[index]
		if template.GroupID == nil {
			continue
		}
		if template.Service != nil && template.Service.Slug == refillServiceSlug {
			return template, nil
		}
		if template.Service == nil && s.services != nil {
			service, err := s.services.FindByID(ctx, template.ServiceID)
			if err != nil {
				if errors.Is(err, repository.ErrNotFound) {
					continue
				}
				return nil, mapRepositoryError(err)
			}
			template.Service = service
			if service.Slug == refillServiceSlug {
				return template, nil
			}
		}
	}
	return nil, nil
}

func taskProductTemplate(
	taskType *domain.TaskType,
	productTypeID *uint64,
) (*domain.TaskTypeProduct, bool) {
	if productTypeID == nil {
		return nil, false
	}
	for index := range taskType.Products {
		if taskType.Products[index].ProductTypeID == *productTypeID {
			return &taskType.Products[index], true
		}
	}
	return nil, false
}

func taskProductTemplateByCode(
	taskType *domain.TaskType,
	productTypeCode string,
) (*domain.TaskTypeProduct, bool) {
	for index := range taskType.Products {
		template := &taskType.Products[index]
		if template.ProductType != nil && template.ProductType.Code == productTypeCode {
			return template, true
		}
	}
	return nil, false
}

func isTonerProduct(product *domain.Product, template *domain.TaskTypeProduct) bool {
	if product.ProductType != nil && product.ProductType.Code == tonerProductTypeCode {
		return true
	}
	return template != nil &&
		template.ProductType != nil &&
		template.ProductType.Code == tonerProductTypeCode
}

func serviceItemInGroup(task *domain.Task, groupID uuid.UUID) *domain.TaskServiceItem {
	for index := range task.Services {
		item := &task.Services[index]
		if item.ServiceGroupID != nil && *item.ServiceGroupID == groupID {
			return item
		}
	}
	return nil
}

func (s *TaskManagement) scanCompletionText(ctx context.Context, task *domain.Task) string {
	typeCodes := make(map[uint64]string)
	if task.TaskTypeID != nil && s.taskTypes != nil {
		if taskType, err := s.taskTypes.FindByID(ctx, *task.TaskTypeID); err == nil {
			for _, template := range taskType.Products {
				if template.ProductType != nil {
					typeCodes[template.ProductTypeID] = template.ProductType.Code
				}
			}
		}
	}

	productActions := make([]string, 0, len(task.Products))
	seen := make(map[string]struct{})
	hasToner := false
	for _, item := range task.Products {
		name := strings.TrimSpace(item.ProductName)
		if name == "" {
			continue
		}
		productTypeCode := ""
		if item.ProductTypeID != nil {
			productTypeCode = typeCodes[*item.ProductTypeID]
		}
		label := productCompletionActionLabel(productTypeCode)
		if label == "Заправка" {
			hasToner = true
		}
		action := fmt.Sprintf("%s: %s", label, name)
		if _, exists := seen[action]; exists {
			continue
		}
		seen[action] = struct{}{}
		productActions = append(productActions, action)
	}

	names := make([]string, 0, len(task.Services)+len(productActions))
	for _, item := range task.Services {
		name := strings.TrimSpace(item.ServiceName)
		if name == "" {
			continue
		}
		if hasToner && strings.Contains(strings.ToLower(name), "заправ") {
			continue
		}
		names = append(names, name)
	}
	names = append(names, productActions...)
	if len(names) == 0 {
		return "Картридж обслужен"
	}
	return strings.Join(names, ", ")
}

func productCompletionActionLabel(productTypeCode string) string {
	if productTypeCode == tonerProductTypeCode {
		return "Заправка"
	}
	return "Установка"
}
