package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"
	"unicode"

	"github.com/google/uuid"

	"officecom/backend/internal/domain"
	"officecom/backend/internal/repository"
)

const (
	maxOrderProducts  = 50
	maxItemQuantity   = 1000
	maxCommentLength  = 2000
	maxContactNameLen = 200
)

type orderNumberAllocator interface {
	NextOrderNumber(ctx context.Context) (string, error)
}

type orderDraftReplacer interface {
	ReplaceDraft(ctx context.Context, draftID uuid.UUID, order *domain.Order) error
}

// CreateOrderTaskInput — задача, создаваемая вместе с заказом.
type CreateOrderTaskInput struct {
	TaskTypeID        uuid.UUID
	EngineerID        *uuid.UUID
	EquipmentIDs      []uint64
	ServiceSelections []TaskServiceSelection
	ProductSelections []TaskProductSelection
	Comment           string
	DueDate           *time.Time
	Attributes        map[string]any
}

// CreateOrderInput — входные данные создания заказа.
type CreateOrderInput struct {
	ActorID   uuid.UUID
	ActorRole domain.Role
	Draft     bool
	DraftID   *uuid.UUID

	ClientID   *uuid.UUID
	EngineerID *uuid.UUID
	Tasks      []CreateOrderTaskInput
	Products   []CreateOrderProductInput
	Equipment  []OrderEquipmentInput

	ContactName     string
	ContactPhone    string
	FulfillmentType domain.FulfillmentType
	Address         string
	Comment         string
	IsAsap          bool
	WorkStartDate   *time.Time
	DueDate         *time.Time
	PaymentMethod   domain.PaymentMethod
}

func normalizeOrderDate(value *time.Time) *time.Time {
	if value == nil {
		return nil
	}
	date := value.UTC()
	return &date
}

// CreateOrderProductInput — товар, добавляемый вместе с заказом.
type CreateOrderProductInput struct {
	ProductID   *uuid.UUID
	EquipmentID *uint64
	Quantity    int
}

// OrderEquipmentInput — оборудование клиента, переданное по заказу.
type OrderEquipmentInput struct {
	Name         string
	Model        string
	Barcode      string
	SerialNumber string
	Comment      string
	TypeID       *uint64
}

func buildEquipment(inputs []OrderEquipmentInput) ([]domain.OrderEquipment, error) {
	equipment := make([]domain.OrderEquipment, 0, len(inputs))
	for _, input := range inputs {
		name := strings.TrimSpace(input.Name)
		model := strings.TrimSpace(input.Model)
		barcode := strings.TrimSpace(input.Barcode)
		serial := strings.TrimSpace(input.SerialNumber)
		comment := strings.TrimSpace(input.Comment)
		if name == "" || len(name) > 200 {
			return nil, invalid("название оборудования обязательно и не должно превышать 200 символов")
		}
		if len(model) > 200 {
			return nil, invalid("модель оборудования не должна превышать 200 символов")
		}
		if barcode == "" || len(barcode) > 200 {
			return nil, invalid("штрихкод обязателен и не должен превышать 200 символов")
		}
		if len(serial) > 200 {
			return nil, invalid("серийный номер не должен превышать 200 символов")
		}
		if len(comment) > 500 {
			return nil, invalid("комментарий к оборудованию слишком длинный")
		}
		var typeID *uint64
		if input.TypeID != nil && *input.TypeID > 0 {
			value := *input.TypeID
			typeID = &value
		}
		equipment = append(equipment, domain.OrderEquipment{
			Name:         name,
			Model:        model,
			Barcode:      barcode,
			SerialNumber: serial,
			Comment:      comment,
			TypeID:       typeID,
		})
	}
	return equipment, nil
}

// ListOrdersInput — параметры списка заказов.
type ListOrdersInput struct {
	ActorID   uuid.UUID
	ActorRole domain.Role

	Status     *domain.OrderStatus
	ClientID   *uuid.UUID
	EngineerID *uuid.UUID
	IsAsap     *bool
	Search     string
	DateFrom   *time.Time
	DateTo     *time.Time
	Page       repository.Page
}

// OrderService — бизнес-логика заказов.
type OrderService struct {
	orders         repository.OrderRepository
	users          repository.UserRepository
	products       repository.ProductRepository
	equipment      repository.EquipmentRepository
	equipmentTypes repository.EquipmentTypeRepository
	clientItems    repository.ClientEquipmentRepository
	competencies   repository.CompetencyRepository
	returns        repository.ReturnRepository
	tasks          repository.TaskRepository
	taskManager    *TaskManagement
	barcodes       *BarcodeService
	attachments    attachmentStorageCleanup
}

// NewOrderService создаёт сервис заказов.
func NewOrderService(
	orders repository.OrderRepository,
	users repository.UserRepository,
	competencies repository.CompetencyRepository,
	taskManager ...*TaskManagement,
) *OrderService {
	result := &OrderService{
		orders:       orders,
		users:        users,
		competencies: competencies,
	}
	if len(taskManager) > 0 {
		result.taskManager = taskManager[0]
	}
	return result
}

// WithProducts подключает справочник товаров для добавления товаров в заказ.
func (s *OrderService) WithProducts(products repository.ProductRepository) *OrderService {
	s.products = products
	return s
}

// WithEquipment подключает оборудование и привязки клиентов.
func (s *OrderService) WithEquipment(
	equipment repository.EquipmentRepository,
	clientItems repository.ClientEquipmentRepository,
) *OrderService {
	s.equipment = equipment
	s.clientItems = clientItems
	return s
}

// WithEquipmentTypes подключает справочник типов оборудования.
func (s *OrderService) WithEquipmentTypes(
	equipmentTypes repository.EquipmentTypeRepository,
) *OrderService {
	s.equipmentTypes = equipmentTypes
	return s
}

// WithBarcodes подключает генератор штрихкодов для купленных картриджей.
func (s *OrderService) WithBarcodes(barcodes *BarcodeService) *OrderService {
	s.barcodes = barcodes
	return s
}

// WithReturns подключает отдельную сущность возвратов.
func (s *OrderService) WithReturns(returns repository.ReturnRepository) *OrderService {
	s.returns = returns
	return s
}

// WithTasks подключает репозиторий задач для назначения ответственного за заказ.
func (s *OrderService) WithTasks(tasks repository.TaskRepository) *OrderService {
	s.tasks = tasks
	return s
}

// WithAttachments подключает очистку файлов при удалении заказа.
func (s *OrderService) WithAttachments(attachments attachmentStorageCleanup) *OrderService {
	s.attachments = attachments
	return s
}

// Create создаёт заказ-корзину, проверяет опции и считает цены.
func (s *OrderService) Create(ctx context.Context, input CreateOrderInput) (*domain.Order, error) {
	if input.ActorRole != domain.RoleManager && input.ActorRole != domain.RoleAdmin {
		return nil, fmt.Errorf("%w: создавать заказы может менеджер или администратор", ErrForbidden)
	}
	if input.Draft && input.DraftID != nil {
		return nil, invalid("нельзя одновременно создать черновик и заполнить существующий")
	}
	if (input.Draft || input.DraftID != nil) &&
		input.ActorRole != domain.RoleManager && input.ActorRole != domain.RoleAdmin {
		return nil, fmt.Errorf("%w: талон может создать только менеджер или администратор", ErrForbidden)
	}
	var draft *domain.Order
	if input.DraftID != nil {
		var err error
		draft, err = s.findOrder(ctx, *input.DraftID)
		if err != nil {
			return nil, err
		}
		if draft.Status != domain.OrderStatusNew {
			return nil, conflict("заполнить можно только заказ в статусе «Новый»")
		}
	}

	clientID, managerID, engineerID, err := s.resolveParticipants(ctx, input)
	if err != nil {
		return nil, err
	}
	if input.Draft && clientID == nil {
		return nil, invalid("для генерации талона выберите клиента")
	}

	order := &domain.Order{
		ID:              uuid.New(),
		ClientID:        clientID,
		ManagerID:       managerID,
		EngineerID:      engineerID,
		FulfillmentType: input.FulfillmentType,
		Address:         strings.TrimSpace(input.Address),
		ContactName:     strings.TrimSpace(input.ContactName),
		ContactPhone:    strings.TrimSpace(input.ContactPhone),
		Comment:         strings.TrimSpace(input.Comment),
		IsAsap:          input.IsAsap,
		WorkStartDate:   normalizeOrderDate(input.WorkStartDate),
		Status:          domain.OrderStatusFormed,
		PaymentMethod:   input.PaymentMethod,
		PaymentStatus:   domain.PaymentStatusUnpaid,
		Currency:        "RUB",
	}

	if order.PaymentMethod == "" {
		order.PaymentMethod = domain.PaymentMethodCash
	}
	if !order.PaymentMethod.Valid() {
		return nil, invalid("неподдерживаемый способ оплаты %q", order.PaymentMethod)
	}
	if !order.FulfillmentType.Valid() {
		return nil, invalid("неподдерживаемый способ получения %q", order.FulfillmentType)
	}
	if order.FulfillmentType == domain.FulfillmentDelivery && order.Address == "" {
		return nil, invalid("для доставки обязателен адрес")
	}
	if order.FulfillmentType != domain.FulfillmentDelivery {
		order.Address = ""
	}

	if order.ContactName == "" || order.ContactPhone == "" {
		if err := s.fillContactFromClient(ctx, order); err != nil {
			return nil, err
		}
	}
	if len(order.ContactName) > maxContactNameLen {
		return nil, invalid("контактное лицо слишком длинное")
	}
	if order.ContactPhone != "" {
		if err := validatePhone(order.ContactPhone); err != nil {
			return nil, err
		}
	}
	if len(order.Comment) > maxCommentLength {
		return nil, invalid("комментарий слишком длинный")
	}

	if input.DueDate != nil {
		due := input.DueDate.UTC()
		if due.Before(time.Now().UTC().Add(-time.Minute)) {
			return nil, invalid("дата выполнения не может быть в прошлом")
		}
		order.DueDate = &due
	}

	currency := "RUB"
	if len(input.Tasks) > 0 {
		if input.ActorRole != domain.RoleManager && input.ActorRole != domain.RoleAdmin {
			return nil, fmt.Errorf("%w: задачи в заказе может создавать менеджер или администратор", ErrForbidden)
		}
		if s.taskManager == nil {
			return nil, fmt.Errorf("task manager is not configured")
		}
		order.Currency = currency
	} else if len(input.Products) > 0 {
		order.Currency = currency
	} else if input.Draft {
		order.Currency = currency
	} else {
		return nil, invalid("заказ должен содержать задачу или товар")
	}

	equipment, err := buildEquipment(input.Equipment)
	if err != nil {
		return nil, err
	}
	order.Equipment = equipment
	products, err := s.buildOrderProducts(ctx, order.ID, input.ActorID, input.ActorRole, input.Products)
	if err != nil {
		return nil, err
	}
	order.Products = products
	if len(products) > 0 && order.ClientID == nil {
		return nil, invalid("для продажи оборудования выберите клиента")
	}
	if len(input.Tasks) > 0 {
		if s.taskManager == nil {
			return nil, fmt.Errorf("task manager is not configured")
		}
		tasks, err := s.buildOrderTasks(ctx, order, input.Tasks)
		if err != nil {
			return nil, err
		}
		order.Tasks = tasks
		existingEquipment := make(map[string]struct{}, len(order.Equipment))
		for _, item := range order.Equipment {
			existingEquipment[item.Barcode] = struct{}{}
		}
		for _, task := range tasks {
			for _, item := range task.Equipment {
				if _, exists := existingEquipment[item.EquipmentBarcode]; exists {
					continue
				}
				existingEquipment[item.EquipmentBarcode] = struct{}{}
				name := strings.TrimSpace(item.EquipmentName)
				if name == "" {
					name = item.EquipmentBarcode
				}
				order.Equipment = append(order.Equipment, domain.OrderEquipment{
					Name:    name,
					Barcode: item.EquipmentBarcode,
				})
			}
		}
	}
	if order.EngineerID != nil {
		for index := range order.Tasks {
			if order.Tasks[index].EngineerID == nil {
				order.Tasks[index].EngineerID = order.EngineerID
			}
		}
	}

	if order.EngineerID != nil {
		if input.ActorRole == domain.RoleClient {
			return nil, fmt.Errorf("%w: клиент не может назначать инженера", ErrForbidden)
		}
		if err := s.ensureCompetent(ctx, *order.EngineerID, order.Tasks); err != nil {
			return nil, err
		}
	}

	token, err := domain.NewPublicToken()
	if err != nil {
		return nil, fmt.Errorf("generate public token: %w", err)
	}
	order.PublicToken = token
	if input.DraftID == nil || (draft != nil && draft.Number == "") {
		number, err := s.nextOrderNumber(ctx)
		if err != nil {
			return nil, err
		}
		order.Number = number
	}

	initialStatus := domain.OrderStatusFormed
	initialComment := "Заказ создан и оформлен"
	if input.Draft {
		initialStatus = domain.OrderStatusNew
		initialComment = "Заказ создан"
	} else if len(order.Tasks) == 0 && len(order.Products) > 0 {
		initialStatus = domain.OrderStatusReady
		initialComment = "Заказ создан и готов: только товары"
	}
	order.Status = initialStatus
	order.StatusHistory = []domain.OrderStatusHistory{{
		OrderID:     order.ID,
		Status:      initialStatus,
		Comment:     initialComment,
		ChangedByID: &input.ActorID,
	}}

	if draft != nil {
		order.ID = draft.ID
		if draft.Number != "" {
			order.Number = draft.Number
		}
		order.PublicToken = draft.PublicToken
		order.CreatedAt = draft.CreatedAt
		replacer, ok := s.orders.(orderDraftReplacer)
		if !ok {
			return nil, fmt.Errorf("order repository does not support draft replacement")
		}
		if err := replacer.ReplaceDraft(ctx, draft.ID, order); err != nil {
			return nil, mapRepositoryError(err)
		}
	} else {
		if err := s.orders.Create(ctx, order); err != nil {
			return nil, mapRepositoryError(err)
		}
	}
	created, err := s.orders.FindByID(ctx, order.ID)
	if err != nil {
		return nil, mapRepositoryError(err)
	}
	if s.taskManager != nil {
		s.taskManager.RecordInitialEngineerAssignments(ctx, created.Tasks, input.ActorID)
	}
	return created, nil
}

func (s *OrderService) nextOrderNumber(ctx context.Context) (string, error) {
	allocator, ok := s.orders.(orderNumberAllocator)
	if !ok {
		return "", nil
	}
	number, err := allocator.NextOrderNumber(ctx)
	if err != nil {
		return "", mapRepositoryError(err)
	}
	return number, nil
}

func (s *OrderService) buildOrderTasks(
	ctx context.Context,
	order *domain.Order,
	inputs []CreateOrderTaskInput,
) ([]domain.Task, error) {
	tasks := make([]domain.Task, 0, len(inputs))
	for _, taskInput := range inputs {
		task, err := s.taskManager.Build(ctx, order, CreateTaskInput{
			ActorID:           uuid.Nil,
			ActorRole:         domain.RoleManager,
			OrderID:           order.ID,
			TaskTypeID:        taskInput.TaskTypeID,
			EngineerID:        taskInput.EngineerID,
			EquipmentIDs:      taskInput.EquipmentIDs,
			ServiceSelections: taskInput.ServiceSelections,
			ProductSelections: taskInput.ProductSelections,
			Comment:           taskInput.Comment,
			DueDate:           taskInput.DueDate,
			Attributes:        taskInput.Attributes,
		})
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, *task)
	}
	return tasks, nil
}

// AddOrderProduct добавляет отдельный товар в заказ.
func (s *OrderService) AddProduct(
	ctx context.Context,
	actorID uuid.UUID,
	role domain.Role,
	orderID, productID uuid.UUID,
	equipmentID *uint64,
	quantity int,
) (*domain.Order, error) {
	if s.products == nil {
		return nil, fmt.Errorf("product repository is not configured")
	}
	if quantity < 1 || quantity > maxItemQuantity {
		return nil, invalid("количество должно быть от 1 до %d", maxItemQuantity)
	}
	order, err := s.findOrder(ctx, orderID)
	if err != nil {
		return nil, err
	}
	if err := s.ensureProductAccess(order, actorID, role); err != nil {
		return nil, err
	}
	var item *domain.OrderProduct
	if equipmentID != nil {
		if quantity != 1 {
			return nil, invalid("оборудование продаётся в количестве 1")
		}
		equipmentItem, err := s.equipmentForSale(ctx, *equipmentID)
		if err != nil {
			return nil, err
		}
		if equipmentItem.SalePrice <= 0 {
			return nil, invalid("укажите цену продажи оборудования")
		}
		item = &domain.OrderProduct{
			OrderID:     orderID,
			EquipmentID: equipmentID,
			ProductName: equipmentItem.Name,
			Quantity:    1,
			Unit:        "шт",
			UnitPrice:   equipmentItem.SalePrice,
			TotalPrice:  equipmentItem.SalePrice,
			CreatedBy:   &actorID,
		}
	} else {
		product, err := s.products.FindByID(ctx, productID)
		if err != nil {
			return nil, mapRepositoryError(err)
		}
		item = &domain.OrderProduct{
			OrderID:     orderID,
			ProductID:   &product.ID,
			ProductName: product.Name,
			Unit:        product.Unit,
			Quantity:    quantity,
			UnitPrice:   product.Price,
			TotalPrice:  product.Price * float64(quantity),
			CreatedBy:   &actorID,
		}
	}
	if err := s.orders.AddProduct(ctx, item); err != nil {
		return nil, mapRepositoryError(err)
	}
	if err := s.orders.RecalculateTotal(ctx, orderID); err != nil {
		return nil, mapRepositoryError(err)
	}
	kind := "Добавлен товар"
	if item.EquipmentID != nil {
		kind = "Добавлено оборудование"
	}
	if err := s.recordEvent(
		ctx, order, actorID, "product_added",
		fmt.Sprintf("%s «%s» × %d — %.2f %s", kind, item.ProductName, item.Quantity, item.TotalPrice, order.Currency),
	); err != nil {
		return nil, err
	}
	return s.findOrder(ctx, orderID)
}

// RemoveOrderProduct удаляет отдельный товар из заказа.
func (s *OrderService) RemoveProduct(
	ctx context.Context,
	actorID uuid.UUID,
	role domain.Role,
	orderID, orderProductID uuid.UUID,
) (*domain.Order, error) {
	order, err := s.findOrder(ctx, orderID)
	if err != nil {
		return nil, err
	}
	if err := s.ensureProductAccess(order, actorID, role); err != nil {
		return nil, err
	}
	item, err := s.orders.FindProduct(ctx, orderID, orderProductID)
	if err != nil {
		return nil, mapRepositoryError(err)
	}
	if s.returns != nil {
		if _, err := s.returns.FindByOrderProduct(ctx, orderProductID); err == nil {
			return nil, conflict("нельзя удалить товар, по которому уже оформлен возврат")
		} else if !errors.Is(err, repository.ErrNotFound) {
			return nil, mapRepositoryError(err)
		}
	}
	if err := s.orders.DeleteProduct(ctx, item); err != nil {
		return nil, mapRepositoryError(err)
	}
	if err := s.orders.RecalculateTotal(ctx, orderID); err != nil {
		return nil, mapRepositoryError(err)
	}
	if err := s.recordEvent(
		ctx, order, actorID, "product_removed",
		fmt.Sprintf("Удалена позиция «%s» × %d — %.2f %s", item.ProductName, item.Quantity, item.TotalPrice, order.Currency),
	); err != nil {
		return nil, err
	}
	return s.findOrder(ctx, orderID)
}

func engineerAssignedToOrder(order *domain.Order, actorID uuid.UUID) bool {
	if order.EngineerID != nil && *order.EngineerID == actorID {
		return true
	}
	for _, task := range order.Tasks {
		if task.EngineerID != nil && *task.EngineerID == actorID {
			return true
		}
	}
	return false
}

func (s *OrderService) ensureProductAccess(
	order *domain.Order,
	actorID uuid.UUID,
	role domain.Role,
) error {
	if order.Status == domain.OrderStatusCompleted {
		return conflict("нельзя изменять завершённый заказ")
	}
	if role == domain.RoleManager || role == domain.RoleAdmin {
		return nil
	}
	if role == domain.RoleEngineer {
		return fmt.Errorf("%w: инженер не может менять состав заказа", ErrForbidden)
	}
	return fmt.Errorf("%w: добавлять товары может менеджер", ErrForbidden)
}

// List возвращает заказы с ролевой фильтрацией.
func (s *OrderService) List(ctx context.Context, input ListOrdersInput) ([]domain.Order, int64, error) {
	if !input.ActorRole.Valid() {
		return nil, 0, fmt.Errorf("%w: неизвестная роль", ErrForbidden)
	}
	if input.Status != nil && !input.Status.Valid() {
		return nil, 0, invalid("неподдерживаемый статус %q", *input.Status)
	}

	filter := repository.OrderFilter{
		Status:    input.Status,
		IsAsap:    input.IsAsap,
		Search:    input.Search,
		DateFrom:  input.DateFrom,
		DateTo:    input.DateTo,
		Page:      input.Page,
	}

	switch input.ActorRole {
	case domain.RoleClient:
		filter.ClientID = &input.ActorID
	case domain.RoleEngineer:
		filter.TaskEngineerID = &input.ActorID
	case domain.RoleManager, domain.RoleAdmin:
		filter.ClientID = input.ClientID
		filter.TaskEngineerID = input.EngineerID
	default:
		return nil, 0, fmt.Errorf("%w: неизвестная роль", ErrForbidden)
	}
	orders, total, err := s.orders.List(ctx, filter)
	if err != nil {
		return nil, 0, mapRepositoryError(err)
	}
	return orders, total, nil
}

// ExportOrders возвращает все подходящие заказы с составом для JSON-выгрузки.
func (s *OrderService) ExportOrders(
	ctx context.Context,
	input ListOrdersInput,
) ([]domain.Order, error) {
	if input.ActorRole != domain.RoleManager && input.ActorRole != domain.RoleAdmin {
		return nil, fmt.Errorf("%w: выгружать заказы может менеджер или администратор", ErrForbidden)
	}
	const pageLimit = 100
	input.Page = repository.Page{Limit: pageLimit}
	result := make([]domain.Order, 0)
	for {
		orders, total, err := s.List(ctx, input)
		if err != nil {
			return nil, err
		}
		for _, order := range orders {
			full, err := s.findOrder(ctx, order.ID)
			if err != nil {
				return nil, err
			}
			result = append(result, *full)
		}
		if len(orders) == 0 || len(result) >= int(total) {
			break
		}
		input.Page.Offset += pageLimit
	}
	return result, nil
}

// Get возвращает заказ, если он доступен пользователю.
func (s *OrderService) Get(ctx context.Context, actorID uuid.UUID, role domain.Role, orderID uuid.UUID) (*domain.Order, error) {
	order, err := s.findOrder(ctx, orderID)
	if err != nil {
		return nil, err
	}

	switch role {
	case domain.RoleManager, domain.RoleAdmin:
		return order, nil
	case domain.RoleClient:
		if order.ClientID != nil && *order.ClientID == actorID {
			return order, nil
		}
	case domain.RoleEngineer:
		if engineerAssignedToOrder(order, actorID) {
			return order, nil
		}
		// Инженер видит заказ, из пула которого он может взять задачу.
		// Изменять такой заказ он не может.
		if hasClaimableTask(order) {
			return order, nil
		}
		if order.Status == domain.OrderStatusNew {
			if err := s.ensureCompetent(ctx, actorID, order.Tasks); err != nil {
				return nil, err
			}
			return order, nil
		}
	}

	return nil, fmt.Errorf("%w: заказ недоступен", ErrForbidden)
}

// hasClaimableTask сообщает, что в заказе есть задача, которую инженер может
// взять в работу: задача без исполнителя в оформленном заказе.
func hasClaimableTask(order *domain.Order) bool {
	if order.Status != domain.OrderStatusFormed {
		return false
	}
	for _, task := range order.Tasks {
		if task.EngineerID == nil && task.ExternalID == "" {
			return true
		}
	}
	return false
}

// SetStatus вручную меняет статус заказа (менеджер/администратор).
func (s *OrderService) SetStatus(
	ctx context.Context,
	actorID uuid.UUID,
	role domain.Role,
	orderID uuid.UUID,
	status domain.OrderStatus,
	comment string,
) (*domain.Order, error) {
	if role != domain.RoleManager && role != domain.RoleAdmin {
		return nil, fmt.Errorf("%w: менять статус может менеджер или администратор", ErrForbidden)
	}
	if !status.Valid() {
		return nil, invalid("неподдерживаемый статус %q", status)
	}

	order, err := s.findOrder(ctx, orderID)
	if err != nil {
		return nil, err
	}
	if order.Status == status {
		return order, nil
	}
	if !order.Status.CanTransitionTo(status) {
		return nil, conflict("нельзя перейти из статуса %q в %q", order.Status, status)
	}
	switch status {
	case domain.OrderStatusReady:
		if !allWorkResolved(order) {
			return nil, conflict("нельзя перевести заказ в статус «Готов»: остались незавершённые задачи")
		}
	case domain.OrderStatusCompleted:
		return nil, conflict("статус «Завершён» выставляется после подтверждения оплаты")
	}

	order.Status = status
	comment = strings.TrimSpace(comment)
	if comment == "" {
		comment = fmt.Sprintf("Статус: %d · %s", status.Code(), status.Label())
	}
	if len(comment) > maxCommentLength {
		return nil, invalid("комментарий слишком длинный")
	}

	history := s.history(order.ID, actorID, status, comment)
	if err := s.orders.UpdateWithHistory(ctx, order, history); err != nil {
		return nil, mapRepositoryError(err)
	}
	return s.findOrder(ctx, order.ID)
}

// Assign — менеджер назначает инженера.
func (s *OrderService) Assign(
	ctx context.Context,
	actorID uuid.UUID,
	role domain.Role,
	orderID, engineerID uuid.UUID,
) (*domain.Order, error) {
	if role != domain.RoleManager && role != domain.RoleAdmin {
		return nil, fmt.Errorf("%w: назначать инженера может менеджер", ErrForbidden)
	}

	order, err := s.findOrder(ctx, orderID)
	if err != nil {
		return nil, err
	}
	if order.Status == domain.OrderStatusCompleted {
		return nil, conflict("нельзя назначить инженера на завершённый заказ")
	}

	engineer, err := s.users.FindByID(ctx, engineerID)
	if err != nil {
		return nil, mapRepositoryError(err)
	}
	if engineer.Role != domain.RoleEngineer || !engineer.IsActive {
		return nil, invalid("пользователь не является активным инженером")
	}
	if err := s.ensureCompetent(ctx, engineerID, order.Tasks); err != nil {
		return nil, err
	}

	order.EngineerID = &engineerID
	oldTasks := append([]domain.Task(nil), order.Tasks...)
	if s.tasks != nil {
		if err := s.tasks.AssignEngineerByOrder(ctx, order.ID, engineerID); err != nil {
			return nil, mapRepositoryError(err)
		}
	}
	history := s.history(
		order.ID,
		actorID,
		order.Status,
		fmt.Sprintf("Назначен инженер: %s", engineer.DisplayName()),
	)

	if err := s.orders.UpdateWithHistory(ctx, order, history); err != nil {
		return nil, mapRepositoryError(err)
	}
	if s.taskManager != nil {
		s.taskManager.RecordOrderEngineerAssignments(ctx, oldTasks, engineerID, actorID)
	}
	return s.findOrder(ctx, order.ID)
}

// ConfirmPayment — менеджер подтверждает оплату наличными.
func (s *OrderService) ConfirmPayment(
	ctx context.Context,
	actorID uuid.UUID,
	role domain.Role,
	orderID uuid.UUID,
) (*domain.Order, error) {
	if role != domain.RoleManager && role != domain.RoleAdmin {
		return nil, fmt.Errorf("%w: подтвердить оплату может менеджер", ErrForbidden)
	}

	order, err := s.findOrder(ctx, orderID)
	if err != nil {
		return nil, err
	}
	if order.Status == domain.OrderStatusCompleted {
		return order, nil
	}
	if order.PaymentStatus == domain.PaymentStatusRefunded {
		return nil, conflict("нельзя подтвердить оплату заказа с возвратом")
	}
	if order.Status != domain.OrderStatusReady {
		return nil, conflict("подтвердить оплату можно только для готового заказа")
	}
	if !allWorkResolved(order) {
		return nil, conflict("нельзя подтвердить оплату: не все задачи выполнены")
	}
	balance := roundMoney(order.TotalPrice - (order.PaidAmount - order.RefundedAmount))
	if order.PaymentStatus == domain.PaymentStatusPartialRefunded && balance > 0 {
		return nil, conflict("нельзя подтвердить оплату заказа с возвратом")
	}
	if balance > 0 {
		operation := &domain.OrderPaymentOperation{
			OrderID:     order.ID,
			Kind:        domain.PaymentOperationPayment,
			Amount:      balance,
			Method:      string(order.PaymentMethod),
			Comment:     "Оплата при завершении заказа",
			CreatedByID: &actorID,
		}
		if err := s.orders.AddPaymentOperation(ctx, operation); err != nil {
			return nil, mapRepositoryError(err)
		}
		order, err = s.findOrder(ctx, order.ID)
		if err != nil {
			return nil, mapRepositoryError(err)
		}
	}

	now := time.Now().UTC()
	order.PaidAt = &now
	order.Status = domain.OrderStatusCompleted
	history := s.history(
		order.ID, actorID, order.Status,
		fmt.Sprintf(
			"Оплата подтверждена: %.2f %s, способ — %s",
			order.TotalPrice, order.Currency, order.PaymentMethod,
		),
	)
	history.EventType = "payment_confirmed"
	if err := s.orders.UpdateWithHistory(ctx, order, history); err != nil {
		return nil, mapRepositoryError(err)
	}
	return s.findOrder(ctx, order.ID)
}

func normalizePaymentOperationMethod(raw string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "", "cash":
		return "cash", nil
	case "card":
		return "card", nil
	case "transfer":
		return "transfer", nil
	default:
		return "", invalid("неизвестный способ оплаты")
	}
}

// RecordPayment фиксирует частичный платёж по заказу.
func (s *OrderService) RecordPayment(
	ctx context.Context,
	actorID uuid.UUID,
	role domain.Role,
	orderID uuid.UUID,
	amount float64,
	method string,
	comment string,
) (*domain.Order, error) {
	if role != domain.RoleManager && role != domain.RoleAdmin {
		return nil, fmt.Errorf("%w: вносить оплату может менеджер", ErrForbidden)
	}
	amount = roundMoney(amount)
	if amount <= 0 {
		return nil, invalid("сумма платежа должна быть больше нуля")
	}
	method, err := normalizePaymentOperationMethod(method)
	if err != nil {
		return nil, err
	}
	order, err := s.findOrder(ctx, orderID)
	if err != nil {
		return nil, err
	}
	balance := roundMoney(order.TotalPrice - (order.PaidAmount - order.RefundedAmount))
	if balance <= 0 {
		return nil, conflict("у заказа нет задолженности")
	}
	if amount > balance {
		return nil, invalid("сумма платежа больше остатка")
	}
	operation := &domain.OrderPaymentOperation{
		OrderID:     order.ID,
		Kind:        domain.PaymentOperationPayment,
		Amount:      amount,
		Method:      method,
		Comment:     strings.TrimSpace(comment),
		CreatedByID: &actorID,
	}
	if err := s.orders.AddPaymentOperation(ctx, operation); err != nil {
		return nil, mapRepositoryError(err)
	}
	return s.findOrder(ctx, order.ID)
}

// RecordRefund фиксирует возврат переплаты по заказу.
func (s *OrderService) RecordRefund(
	ctx context.Context,
	actorID uuid.UUID,
	role domain.Role,
	orderID uuid.UUID,
	amount float64,
	method string,
	comment string,
) (*domain.Order, error) {
	if role != domain.RoleManager && role != domain.RoleAdmin {
		return nil, fmt.Errorf("%w: оформлять возврат может менеджер", ErrForbidden)
	}
	amount = roundMoney(amount)
	if amount <= 0 {
		return nil, invalid("сумма возврата должна быть больше нуля")
	}
	method, err := normalizePaymentOperationMethod(method)
	if err != nil {
		return nil, err
	}
	order, err := s.findOrder(ctx, orderID)
	if err != nil {
		return nil, err
	}
	credit := roundMoney((order.PaidAmount - order.RefundedAmount) - order.TotalPrice)
	if credit <= 0 {
		return nil, conflict("у заказа нет переплаты для возврата")
	}
	if amount > credit {
		return nil, invalid("сумма возврата больше переплаты")
	}
	operation := &domain.OrderPaymentOperation{
		OrderID:     order.ID,
		Kind:        domain.PaymentOperationRefund,
		Amount:      amount,
		Method:      method,
		Comment:     strings.TrimSpace(comment),
		CreatedByID: &actorID,
	}
	if err := s.orders.AddPaymentOperation(ctx, operation); err != nil {
		return nil, mapRepositoryError(err)
	}
	return s.findOrder(ctx, order.ID)
}

// AddExtraCharge добавляет дополнительную сумму к итогу заказа.
func (s *OrderService) AddExtraCharge(
	ctx context.Context,
	actorID uuid.UUID,
	role domain.Role,
	orderID uuid.UUID,
	amount float64,
	comment string,
) (*domain.Order, error) {
	if role != domain.RoleManager && role != domain.RoleAdmin {
		return nil, fmt.Errorf("%w: добавлять сумму может менеджер", ErrForbidden)
	}
	amount = roundMoney(amount)
	if amount <= 0 {
		return nil, invalid("дополнительная сумма должна быть больше нуля")
	}
	comment = strings.TrimSpace(comment)
	if comment == "" {
		return nil, invalid("укажите комментарий к дополнительной сумме")
	}
	if len(comment) > maxCommentLength {
		return nil, invalid("комментарий к дополнительной сумме слишком длинный")
	}
	order, err := s.findOrder(ctx, orderID)
	if err != nil {
		return nil, err
	}
	if order.Status == domain.OrderStatusCompleted {
		return nil, conflict("нельзя добавлять суммы в завершённый заказ")
	}
	extra := &domain.OrderExtraCharge{
		OrderID:     order.ID,
		Amount:      amount,
		Comment:     comment,
		CreatedByID: &actorID,
	}
	if err := s.orders.AddExtraCharge(ctx, extra); err != nil {
		return nil, mapRepositoryError(err)
	}
	return s.findOrder(ctx, order.ID)
}

// RemoveExtraCharge удаляет дополнительную сумму из заказа.
func (s *OrderService) RemoveExtraCharge(
	ctx context.Context,
	actorID uuid.UUID,
	role domain.Role,
	orderID, extraID uuid.UUID,
) (*domain.Order, error) {
	if role != domain.RoleManager && role != domain.RoleAdmin {
		return nil, fmt.Errorf("%w: удалять сумму может менеджер", ErrForbidden)
	}
	order, err := s.findOrder(ctx, orderID)
	if err != nil {
		return nil, err
	}
	if order.Status == domain.OrderStatusCompleted {
		return nil, conflict("нельзя изменять суммы завершённого заказа")
	}
	if err := s.orders.DeleteExtraCharge(ctx, orderID, extraID); err != nil {
		return nil, mapRepositoryError(err)
	}
	return s.findOrder(ctx, order.ID)
}

// IssueEquipment оформляет выбранные позиции заказа как оборудование клиента.
func (s *OrderService) IssueEquipment(
	ctx context.Context,
	actorID uuid.UUID,
	role domain.Role,
	orderID uuid.UUID,
	productIDs []uuid.UUID,
) (*domain.Order, error) {
	if role != domain.RoleManager && role != domain.RoleAdmin {
		return nil, fmt.Errorf("%w: оформлять оборудование может менеджер", ErrForbidden)
	}
	if len(productIDs) == 0 {
		return nil, invalid("выберите товары для оформления")
	}

	order, err := s.findOrder(ctx, orderID)
	if err != nil {
		return nil, err
	}
	if order.ClientID == nil {
		return nil, invalid("для оформления оборудования выберите клиента")
	}

	selected := make([]domain.OrderProduct, 0, len(productIDs))
	seen := make(map[uuid.UUID]struct{}, len(productIDs))
	for _, productID := range productIDs {
		if productID == uuid.Nil {
			return nil, invalid("не указан товар")
		}
		if _, exists := seen[productID]; exists {
			return nil, invalid("товар указан дважды")
		}
		seen[productID] = struct{}{}
		var product *domain.OrderProduct
		for index := range order.Products {
			if order.Products[index].ID == productID {
				product = &order.Products[index]
				break
			}
		}
		if product == nil {
			return nil, invalid("товар не найден в заказе")
		}
		if product.EquipmentIssuedAt != nil {
			return nil, conflict("оборудование по товару уже оформлено")
		}
		selected = append(selected, *product)
	}

	created, err := s.assignSoldEquipment(ctx, order, selected)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	for index := range selected {
		selected[index].EquipmentIssuedAt = &now
		if err := s.orders.UpdateProduct(ctx, &selected[index]); err != nil {
			return nil, mapRepositoryError(err)
		}
	}

	updated, err := s.findOrder(ctx, order.ID)
	if err != nil {
		return nil, mapRepositoryError(err)
	}
	updated.PurchasedEquipment = created
	return updated, nil
}

// Delete удаляет заказ вместе с задачами, товарами, возвратами и историей.
//
// Удалять может только администратор. Оплаченный заказ удалять нельзя:
// по нему уже прошли деньги, и он должен остаться в учёте.
func (s *OrderService) Delete(
	ctx context.Context,
	actorID uuid.UUID,
	role domain.Role,
	orderID uuid.UUID,
) error {
	if role != domain.RoleAdmin {
		return fmt.Errorf("%w: удалять заказы может только администратор", ErrForbidden)
	}

	order, err := s.findOrder(ctx, orderID)
	if err != nil {
		return err
	}
	if order.PaymentStatus != domain.PaymentStatusUnpaid || order.PaidAmount > 0 {
		return conflict("нельзя удалить оплаченный заказ")
	}

	storagePaths := make([]string, 0)
	if s.attachments != nil {
		orderPaths, err := s.attachments.StoragePathsForOwner(
			ctx,
			domain.AttachmentOwnerOrder,
			orderID,
		)
		if err != nil {
			return err
		}
		storagePaths = append(storagePaths, orderPaths...)
		for _, task := range order.Tasks {
			taskPaths, err := s.attachments.StoragePathsForOwner(
				ctx,
				domain.AttachmentOwnerTask,
				task.ID,
			)
			if err != nil {
				return err
			}
			storagePaths = append(storagePaths, taskPaths...)
		}
	}
	if err := s.orders.Delete(ctx, orderID); err != nil {
		return mapRepositoryError(err)
	}
	if s.attachments != nil {
		s.attachments.RemoveStorageFiles(storagePaths)
	}
	return nil
}

// ClaimForProcessing — менеджер закрепляет заказ за собой.
//
// Менеджер становится ответственным за заказ (manager_id). Статус при этом не
// меняется: заказ уже создан оформленным.
// Повторный вызов тем же менеджером идемпотентен.
// ClaimForProcessing назначает менеджера ответственным за заказ.
//
// Заказ создаётся сразу оформленным, поэтому «взятие в оформление» больше не
// меняет статус — оно только закрепляет ответственного менеджера.
// Повторный вызов тем же менеджером идемпотентен.
func (s *OrderService) ClaimForProcessing(
	ctx context.Context,
	actorID uuid.UUID,
	role domain.Role,
	orderID uuid.UUID,
) (*domain.Order, error) {
	if role != domain.RoleManager && role != domain.RoleAdmin {
		return nil, fmt.Errorf("%w: взять заказ на оформление может менеджер", ErrForbidden)
	}

	order, err := s.findOrder(ctx, orderID)
	if err != nil {
		return nil, err
	}
	if order.Status == domain.OrderStatusCompleted {
		return nil, conflict("нельзя взять в работу завершённый заказ")
	}
	if order.ManagerID != nil {
		if *order.ManagerID == actorID {
			return order, nil
		}
		return nil, conflict("заказ уже взят другим менеджером")
	}

	order.ManagerID = &actorID
	history := s.history(
		order.ID,
		actorID,
		order.Status,
		"Менеджер взял заказ в оформление",
	)

	if err := s.orders.UpdateWithHistory(ctx, order, history); err != nil {
		return nil, mapRepositoryError(err)
	}
	return s.findOrder(ctx, order.ID)
}

func (s *OrderService) findOrder(ctx context.Context, orderID uuid.UUID) (*domain.Order, error) {
	order, err := s.orders.FindByID(ctx, orderID)
	if err != nil {
		return nil, mapRepositoryError(err)
	}
	return order, nil
}

// fillContactFromClient подставляет контактные данные из профиля клиента,
// если в заказе они не указаны.
func (s *OrderService) fillContactFromClient(ctx context.Context, order *domain.Order) error {
	if order.ClientID == nil {
		return nil
	}
	client, err := s.users.FindByID(ctx, *order.ClientID)
	if err != nil {
		return mapRepositoryError(err)
	}
	if order.ContactName == "" {
		if name := strings.TrimSpace(client.DisplayName()); name != "" {
			order.ContactName = name
		}
	}
	if order.ContactPhone == "" {
		order.ContactPhone = strings.TrimSpace(client.Phone)
	}
	return nil
}

func (s *OrderService) resolveParticipants(
	ctx context.Context,
	input CreateOrderInput,
) (clientID, managerID, engineerID *uuid.UUID, err error) {
	switch input.ActorRole {
	case domain.RoleClient:
		if input.ClientID != nil && *input.ClientID != input.ActorID {
			return nil, nil, nil, fmt.Errorf("%w: клиент может создать заказ только на себя", ErrForbidden)
		}
		actor, err := s.users.FindByID(ctx, input.ActorID)
		if err != nil {
			return nil, nil, nil, mapRepositoryError(err)
		}
		if actor.Role != domain.RoleClient || !actor.IsActive {
			return nil, nil, nil, fmt.Errorf("%w: создать заказ может только активный клиент", ErrForbidden)
		}
		clientID = &input.ActorID

	case domain.RoleManager, domain.RoleAdmin:
		if input.ClientID != nil {
			client, err := s.users.FindByID(ctx, *input.ClientID)
			if errors.Is(err, repository.ErrNotFound) {
				return nil, nil, nil, invalid("клиент не найден")
			}
			if err != nil {
				return nil, nil, nil, mapRepositoryError(err)
			}
			if client.Role != domain.RoleClient || !client.IsActive {
				return nil, nil, nil, invalid("client_id должен указывать на активного клиента")
			}
			clientID = input.ClientID
		}
		managerID = &input.ActorID

	default:
		return nil, nil, nil, fmt.Errorf("%w: неизвестная роль", ErrForbidden)
	}

	if input.EngineerID != nil {
		engineer, err := s.users.FindByID(ctx, *input.EngineerID)
		if errors.Is(err, repository.ErrNotFound) {
			return nil, nil, nil, invalid("инженер не найден")
		}
		if err != nil {
			return nil, nil, nil, mapRepositoryError(err)
		}
		if engineer.Role != domain.RoleEngineer || !engineer.IsActive {
			return nil, nil, nil, invalid("engineer_id должен указывать на активного инженера")
		}
		engineerID = input.EngineerID
	}

	return clientID, managerID, engineerID, nil
}

func (s *OrderService) buildOrderProducts(
	ctx context.Context,
	orderID, actorID uuid.UUID,
	role domain.Role,
	inputs []CreateOrderProductInput,
) ([]domain.OrderProduct, error) {
	if len(inputs) == 0 {
		return []domain.OrderProduct{}, nil
	}
	if role != domain.RoleManager && role != domain.RoleAdmin {
		return nil, fmt.Errorf("%w: товары в заказ может добавлять менеджер или администратор", ErrForbidden)
	}
	if len(inputs) > maxOrderProducts {
		return nil, invalid("слишком много товаров в заказе")
	}

	products := make([]domain.OrderProduct, 0, len(inputs))
	productIndexes := make(map[uuid.UUID]int, len(inputs))
	equipmentSeen := make(map[uint64]bool, len(inputs))
	for _, input := range inputs {
		if input.Quantity < 1 || input.Quantity > maxItemQuantity {
			return nil, invalid("количество должно быть от 1 до %d", maxItemQuantity)
		}
		if input.EquipmentID != nil {
			if input.Quantity != 1 {
				return nil, invalid("оборудование продаётся в количестве 1")
			}
			if equipmentSeen[*input.EquipmentID] {
				return nil, invalid("оборудование уже добавлено в заказ")
			}
			equipment, err := s.equipmentForSale(ctx, *input.EquipmentID)
			if err != nil {
				return nil, err
			}
			if equipment.SalePrice <= 0 {
				return nil, invalid("укажите цену продажи оборудования")
			}
			equipmentSeen[*input.EquipmentID] = true
			products = append(products, domain.OrderProduct{
				OrderID:     orderID,
				EquipmentID: input.EquipmentID,
				ProductName: equipment.Name,
				Quantity:    1,
				Unit:        "шт",
				UnitPrice:   equipment.SalePrice,
				TotalPrice:  equipment.SalePrice,
				CreatedBy:   &actorID,
			})
			continue
		}
		if input.ProductID == nil {
			return nil, invalid("выберите товар")
		}
		if s.products == nil {
			return nil, fmt.Errorf("product repository is not configured")
		}
		product, err := s.products.FindByID(ctx, *input.ProductID)
		if err != nil {
			return nil, mapRepositoryError(err)
		}
		if product.Price < 0 {
			return nil, invalid("цена товара не может быть отрицательной")
		}
		if index, exists := productIndexes[product.ID]; exists {
			products[index].Quantity += input.Quantity
			if products[index].Quantity > maxItemQuantity {
				return nil, invalid("количество должно быть от 1 до %d", maxItemQuantity)
			}
			products[index].TotalPrice = products[index].UnitPrice * float64(products[index].Quantity)
			continue
		}
		productID := product.ID
		productIndexes[product.ID] = len(products)
		products = append(products, domain.OrderProduct{
			OrderID:     orderID,
			ProductID:   &productID,
			ProductName: product.Name,
			Unit:        product.Unit,
			Quantity:    input.Quantity,
			UnitPrice:   product.Price,
			TotalPrice:  product.Price * float64(input.Quantity),
			CreatedBy:   &actorID,
		})
	}
	return products, nil
}

func (s *OrderService) equipmentForSale(
	ctx context.Context,
	equipmentID uint64,
) (*domain.Equipment, error) {
	if s.equipment == nil {
		return nil, fmt.Errorf("equipment repository is not configured")
	}
	equipment, err := s.equipment.FindByID(ctx, equipmentID)
	if err != nil {
		return nil, mapRepositoryError(err)
	}
	if equipment.OwnerType != domain.EquipmentOwnerCompany {
		return nil, invalid("оборудование уже принадлежит клиенту")
	}
	return equipment, nil
}

func (s *OrderService) assignSoldEquipment(
	ctx context.Context,
	order *domain.Order,
	products []domain.OrderProduct,
) ([]domain.ClientEquipment, error) {
	if len(products) == 0 {
		return nil, nil
	}
	if order.ClientID == nil {
		return nil, invalid("для продажи оборудования выберите клиента")
	}
	if s.clientItems == nil {
		return nil, fmt.Errorf("client equipment repository is not configured")
	}
	assigned := make([]domain.ClientEquipment, 0)
	for index := range products {
		if products[index].EquipmentID == nil {
			if products[index].ProductID != nil {
				units, err := s.assignProductAsEquipment(ctx, order, products[index])
				if err != nil {
					return nil, err
				}
				assigned = append(assigned, units...)
			}
			continue
		}
		equipment, err := s.equipmentForSale(ctx, *products[index].EquipmentID)
		if err != nil {
			return nil, err
		}
		links, _, err := s.clientItems.List(ctx, repository.ClientEquipmentFilter{
			EquipmentID: products[index].EquipmentID,
			Page:        repository.Page{Limit: 1},
		})
		if err != nil {
			return nil, mapRepositoryError(err)
		}
		if len(links) > 0 {
			link := links[0]
			link.ClientID = order.ClientID
			link.ClientName = ""
			link.ClientPhone = ""
			if err := s.clientItems.Update(ctx, &link); err != nil {
				return nil, mapRepositoryError(err)
			}
			assigned = append(assigned, link)
		} else {
			if equipment.Barcode == nil || strings.TrimSpace(*equipment.Barcode) == "" {
				return nil, invalid("у оборудования нет штрихкода для привязки к клиенту")
			}
			link := &domain.ClientEquipment{
				Name:        equipment.Name,
				Barcode:     *equipment.Barcode,
				EquipmentID: equipment.ID,
				ClientID:    order.ClientID,
			}
			if err := s.clientItems.Create(ctx, link); err != nil {
				return nil, mapRepositoryError(err)
			}
			assigned = append(assigned, *link)
		}
		equipment.OwnerType = domain.EquipmentOwnerClient
		if err := s.equipment.Update(ctx, equipment); err != nil {
			return nil, mapRepositoryError(err)
		}
	}
	return assigned, nil
}

// assignProductAsEquipment создаёт единицы оборудования для купленных товаров.
func (s *OrderService) assignProductAsEquipment(
	ctx context.Context,
	order *domain.Order,
	product domain.OrderProduct,
) ([]domain.ClientEquipment, error) {
	if product.ProductID == nil {
		return nil, nil
	}
	if s.products == nil || s.equipment == nil || s.clientItems == nil {
		return nil, fmt.Errorf("product equipment dependencies are not configured")
	}
	catalogProduct, err := s.products.FindByID(ctx, *product.ProductID)
	if err != nil {
		return nil, mapRepositoryError(err)
	}
	if catalogProduct.ProductType == nil || catalogProduct.ProductTypeID == nil {
		return nil, invalid("у товара не указан тип оборудования")
	}
	if s.barcodes == nil {
		return nil, fmt.Errorf("equipment barcode service is not configured")
	}
	barcodeKind := "equipment"
	if catalogProduct.ProductType.Code == "cartridge" {
		barcodeKind = "cartridge"
	}

	attributes := make(map[string]any)
	if catalogProduct.Manufacturer != "" {
		attributes["manufacturer"] = catalogProduct.Manufacturer
	}
	if catalogProduct.Vendor != "" {
		attributes["vendor"] = catalogProduct.Vendor
	}
	rawAttributes, err := json.Marshal(attributes)
	if err != nil {
		return nil, err
	}

	quantity := product.Quantity
	if quantity < 1 {
		quantity = 1
	}
	createdLinks := make([]domain.ClientEquipment, 0, quantity)
	for index := 0; index < quantity; index++ {
		barcode, _, err := s.barcodes.Generate(ctx, barcodeKind)
		if err != nil {
			return nil, err
		}
		equipment := &domain.Equipment{
			TypeID:     *catalogProduct.ProductTypeID,
			Name:       catalogProduct.Name,
			Barcode:    &barcode,
			OwnerType:  domain.EquipmentOwnerClient,
			SalePrice:  0,
			Attributes: domain.JSONB(rawAttributes),
		}
		if err := s.equipment.Create(ctx, equipment); err != nil {
			return nil, mapRepositoryError(err)
		}
		link := &domain.ClientEquipment{
			Name:        catalogProduct.Name,
			Barcode:     barcode,
			EquipmentID: equipment.ID,
			ClientID:    order.ClientID,
		}
		if err := s.clientItems.Create(ctx, link); err != nil {
			return nil, mapRepositoryError(err)
		}
		createdLinks = append(createdLinks, *link)
	}
	return createdLinks, nil
}

func roundMoney(value float64) float64 {
	return math.Round(value*100) / 100
}

func (s *OrderService) ensureCompetent(ctx context.Context, engineerID uuid.UUID, tasks []domain.Task) error {
	taskTypeIDs, err := s.competencies.ListTaskTypeIDs(ctx, engineerID)
	if err != nil {
		return mapRepositoryError(err)
	}
	if len(taskTypeIDs) == 0 {
		return nil
	}
	allowed := make(map[uuid.UUID]struct{}, len(taskTypeIDs))
	for _, taskTypeID := range taskTypeIDs {
		allowed[taskTypeID] = struct{}{}
	}
	for _, task := range tasks {
		if task.TaskTypeID == nil {
			continue
		}
		if _, ok := allowed[*task.TaskTypeID]; !ok {
			return fmt.Errorf("%w: инженер не компетентен по типу задачи из заказа", ErrForbidden)
		}
	}
	return nil
}

func (s *OrderService) history(
	orderID, actorID uuid.UUID,
	status domain.OrderStatus,
	comment string,
) *domain.OrderStatusHistory {
	return &domain.OrderStatusHistory{
		OrderID:     orderID,
		Status:      status,
		Comment:     comment,
		ChangedByID: &actorID,
	}
}

func (s *OrderService) recordEvent(
	ctx context.Context,
	order *domain.Order,
	actorID uuid.UUID,
	eventType, comment string,
) error {
	if err := s.orders.AddStatusHistory(ctx, &domain.OrderStatusHistory{
		OrderID:     order.ID,
		Status:      order.Status,
		EventType:   eventType,
		Comment:     comment,
		ChangedByID: &actorID,
	}); err != nil {
		return mapRepositoryError(err)
	}
	return nil
}

func validatePhone(phone string) error {
	digits := 0
	for _, char := range phone {
		if unicode.IsDigit(char) {
			digits++
		}
	}
	if digits < 10 || digits > 15 {
		return invalid("телефон должен содержать от 10 до 15 цифр")
	}
	return nil
}
