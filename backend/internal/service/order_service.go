package service

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/google/uuid"

	"officecom/backend/internal/domain"
	"officecom/backend/internal/repository"
)

const (
	maxOrderItems     = 50
	maxItemQuantity   = 1000
	maxCommentLength  = 2000
	maxContactNameLen = 200
)

// CreateOrderItemInput — одна позиция создаваемого заказа.
type CreateOrderItemInput struct {
	ServiceID uuid.UUID
	Comment   string
	Options   map[string]string
	Quantity  int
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
}

// CreateOrderInput — входные данные создания заказа.
type CreateOrderInput struct {
	ActorID   uuid.UUID
	ActorRole domain.Role

	ClientID   *uuid.UUID
	EngineerID *uuid.UUID
	Items      []CreateOrderItemInput
	Tasks      []CreateOrderTaskInput
	Products   []CreateOrderProductInput
	Equipment  []OrderEquipmentInput

	ContactName     string
	ContactPhone    string
	FulfillmentType domain.FulfillmentType
	Address         string
	Comment         string
	IsAsap          bool
	DueDate         *time.Time
	PaymentMethod   domain.PaymentMethod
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
		equipment = append(equipment, domain.OrderEquipment{
			Name:         name,
			Model:        model,
			Barcode:      barcode,
			SerialNumber: serial,
			Comment:      comment,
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
	ServiceID  *uuid.UUID
	IsAsap     *bool
	Search     string
	DateFrom   *time.Time
	DateTo     *time.Time
	Page       repository.Page
}

// OrderService — бизнес-логика заказов.
type OrderService struct {
	orders       repository.OrderRepository
	users        repository.UserRepository
	services     repository.ServiceRepository
	products     repository.ProductRepository
	equipment    repository.EquipmentRepository
	clientItems  repository.ClientEquipmentRepository
	competencies repository.CompetencyRepository
	taskManager  *TaskManagement
}

// NewOrderService создаёт сервис заказов.
func NewOrderService(
	orders repository.OrderRepository,
	users repository.UserRepository,
	services repository.ServiceRepository,
	competencies repository.CompetencyRepository,
	taskManager ...*TaskManagement,
) *OrderService {
	result := &OrderService{
		orders:       orders,
		users:        users,
		services:     services,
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

// Create создаёт заказ-корзину, проверяет опции и считает цены.
func (s *OrderService) Create(ctx context.Context, input CreateOrderInput) (*domain.Order, error) {
	if !input.ActorRole.Valid() || input.ActorRole == domain.RoleEngineer {
		return nil, fmt.Errorf("%w: создавать заказы может клиент или менеджер", ErrForbidden)
	}

	clientID, managerID, engineerID, err := s.resolveParticipants(ctx, input)
	if err != nil {
		return nil, err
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
		Status:          domain.OrderStatusNew,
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

	if len(input.Tasks) > 0 && len(input.Items) > 0 {
		return nil, invalid("в заказе нельзя одновременно передавать items и tasks")
	}

	var items []domain.OrderItem
	currency := "RUB"
	if len(input.Tasks) > 0 {
		if input.ActorRole != domain.RoleManager && input.ActorRole != domain.RoleAdmin {
			return nil, fmt.Errorf("%w: задачи в заказе может создавать менеджер или администратор", ErrForbidden)
		}
		if s.taskManager == nil {
			return nil, fmt.Errorf("task manager is not configured")
		}
		order.Items = []domain.OrderItem{}
		order.Currency = currency
	} else {
		var err error
		items, _, currency, err = s.buildItems(ctx, order.ID, input.Items)
		if err != nil {
			return nil, err
		}
		order.Items = items
		order.Currency = currency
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
		if input.ActorRole == domain.RoleClient {
			return nil, fmt.Errorf("%w: клиент не может назначать инженера", ErrForbidden)
		}
		if err := s.ensureCompetent(ctx, *order.EngineerID, items); err != nil {
			return nil, err
		}
	}

	token, err := domain.NewPublicToken()
	if err != nil {
		return nil, fmt.Errorf("generate public token: %w", err)
	}
	order.PublicToken = token

	order.StatusHistory = []domain.OrderStatusHistory{{
		OrderID:     order.ID,
		Status:      domain.OrderStatusNew,
		Comment:     "Заказ создан",
		ChangedByID: &input.ActorID,
	}}

	if err := s.orders.Create(ctx, order); err != nil {
		return nil, mapRepositoryError(err)
	}
	created, err := s.orders.FindByID(ctx, order.ID)
	if err != nil {
		return nil, mapRepositoryError(err)
	}
	return created, nil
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
	if order.Status == domain.OrderStatusCompleted || order.Status == domain.OrderStatusCanceled {
		return conflict("нельзя изменять завершённый или отменённый заказ")
	}
	if role == domain.RoleManager || role == domain.RoleAdmin {
		return nil
	}
	if role == domain.RoleEngineer {
		if !engineerAssignedToOrder(order, actorID) {
			return fmt.Errorf("%w: заказ назначен другому инженеру", ErrForbidden)
		}
		return nil
	}
	return fmt.Errorf("%w: добавлять товары может инженер или менеджер", ErrForbidden)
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
		ServiceID: input.ServiceID,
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
		if order.Status == domain.OrderStatusNew {
			if err := s.ensureCompetent(ctx, actorID, order.Items); err != nil {
				return nil, err
			}
			return order, nil
		}
	}

	return nil, fmt.Errorf("%w: заказ недоступен", ErrForbidden)
}

// Take — инженер берёт заказ в работу.
func (s *OrderService) Take(ctx context.Context, actorID uuid.UUID, role domain.Role, orderID uuid.UUID) (*domain.Order, error) {
	if role != domain.RoleEngineer && role != domain.RoleAdmin {
		return nil, fmt.Errorf("%w: взять заказ может инженер", ErrForbidden)
	}

	order, err := s.findOrder(ctx, orderID)
	if err != nil {
		return nil, err
	}
	if order.Status != domain.OrderStatusNew {
		return nil, conflict("заказ уже не в статусе «Новый»")
	}
	if order.EngineerID != nil && *order.EngineerID != actorID {
		return nil, conflict("заказ уже назначен другому инженеру")
	}
	if role == domain.RoleEngineer {
		if err := s.ensureCompetent(ctx, actorID, order.Items); err != nil {
			return nil, err
		}
	}

	order.EngineerID = &actorID
	order.Status = domain.OrderStatusInWork
	history := s.history(order.ID, actorID, order.Status, "Заказ взят в работу")

	if err := s.orders.UpdateWithHistory(ctx, order, history); err != nil {
		return nil, mapRepositoryError(err)
	}
	return s.findOrder(ctx, order.ID)
}

// CompleteItem отмечает отдельную услугу в заказе выполненной.
//
// Перед отметкой обязательно заполняется WorkDone. Отметить услугу может
// назначенный инженер, менеджер или администратор; заказ должен быть в работе.
func (s *OrderService) CompleteItem(
	ctx context.Context,
	actorID uuid.UUID,
	role domain.Role,
	orderID, itemID uuid.UUID,
	workDone string,
) (*domain.Order, error) {
	if role != domain.RoleEngineer && role != domain.RoleManager && role != domain.RoleAdmin {
		return nil, fmt.Errorf("%w: отметить услугу может инженер или менеджер", ErrForbidden)
	}

	order, err := s.findOrder(ctx, orderID)
	if err != nil {
		return nil, err
	}
	if order.Status != domain.OrderStatusInProgress {
		return nil, conflict("отметить услугу можно только в заказе, который в работе")
	}
	if role == domain.RoleEngineer && !engineerAssignedToOrder(order, actorID) {
		return nil, fmt.Errorf("%w: заказ назначен другому инженеру", ErrForbidden)
	}

	var item *domain.OrderItem
	for index := range order.Items {
		if order.Items[index].ID == itemID {
			item = &order.Items[index]
			break
		}
	}
	if item == nil {
		return nil, fmt.Errorf("%w: услуга не найдена в заказе", ErrNotFound)
	}
	if item.CompletedAt != nil {
		return nil, conflict("эта услуга уже отмечена как выполненная")
	}

	workDone = strings.TrimSpace(workDone)
	if workDone == "" {
		return nil, invalid("заполните, что сделано по услуге")
	}
	if len(workDone) > maxCommentLength {
		return nil, invalid("описание выполненной работы слишком длинное")
	}

	now := time.Now().UTC()
	item.WorkDone = workDone
	item.CompletedAt = &now
	if err := s.orders.UpdateItem(ctx, item); err != nil {
		return nil, mapRepositoryError(err)
	}
	return s.findOrder(ctx, order.ID)
}

// UpdateItemPrice повышает стоимость услуги в ходе работы.
func (s *OrderService) UpdateItemPrice(
	ctx context.Context,
	actorID uuid.UUID,
	role domain.Role,
	orderID, itemID uuid.UUID,
	newPrice float64,
	comment string,
) (*domain.Order, error) {
	if role != domain.RoleEngineer && role != domain.RoleManager && role != domain.RoleAdmin {
		return nil, fmt.Errorf("%w: менять цену может инженер, менеджер или администратор", ErrForbidden)
	}

	order, err := s.findOrder(ctx, orderID)
	if err != nil {
		return nil, err
	}
	if role == domain.RoleEngineer {
		if order.Status != domain.OrderStatusInProgress {
			return nil, conflict("менять цену можно только в заказе, который в работе")
		}
		if !engineerAssignedToOrder(order, actorID) {
			return nil, fmt.Errorf("%w: заказ назначен другому инженеру", ErrForbidden)
		}
	}

	var item *domain.OrderItem
	for index := range order.Items {
		if order.Items[index].ID == itemID {
			item = &order.Items[index]
			break
		}
	}
	if item == nil {
		return nil, fmt.Errorf("%w: услуга не найдена в заказе", ErrNotFound)
	}
	if newPrice <= item.UnitPrice {
		return nil, invalid("новая цена должна быть выше текущей")
	}
	if item.InitialUnitPrice <= 0 {
		item.InitialUnitPrice = item.UnitPrice
	}

	comment = strings.TrimSpace(comment)
	if len(comment) > maxCommentLength {
		return nil, invalid("комментарий к изменению цены слишком длинный")
	}

	now := time.Now().UTC()
	item.UnitPrice = newPrice
	item.PriceAdjustmentComment = comment
	item.PriceAdjustedAt = &now
	item.RecalculateTotal()

	if err := s.orders.UpdateItemPrice(ctx, item); err != nil {
		return nil, mapRepositoryError(err)
	}
	return s.findOrder(ctx, order.ID)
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
	if order.Status == domain.OrderStatusCompleted || order.Status == domain.OrderStatusCanceled {
		return nil, conflict("нельзя назначить инженера на завершённый или отменённый заказ")
	}

	engineer, err := s.users.FindByID(ctx, engineerID)
	if err != nil {
		return nil, mapRepositoryError(err)
	}
	if engineer.Role != domain.RoleEngineer || !engineer.IsActive {
		return nil, invalid("пользователь не является активным инженером")
	}
	if err := s.ensureCompetent(ctx, engineerID, order.Items); err != nil {
		return nil, err
	}

	order.EngineerID = &engineerID
	history := s.history(
		order.ID,
		actorID,
		order.Status,
		fmt.Sprintf("Назначен инженер: %s", engineer.DisplayName()),
	)

	if err := s.orders.UpdateWithHistory(ctx, order, history); err != nil {
		return nil, mapRepositoryError(err)
	}
	return s.findOrder(ctx, order.ID)
}

// Complete — завершение заказа.
func (s *OrderService) Complete(
	ctx context.Context,
	actorID uuid.UUID,
	role domain.Role,
	orderID uuid.UUID,
	comment string,
) (*domain.Order, error) {
	if role != domain.RoleEngineer && role != domain.RoleManager && role != domain.RoleAdmin {
		return nil, fmt.Errorf("%w: завершить заказ может инженер или менеджер", ErrForbidden)
	}

	order, err := s.findOrder(ctx, orderID)
	if err != nil {
		return nil, err
	}
	if order.Status != domain.OrderStatusInProgress {
		return nil, conflict("завершить можно только заказ в работе")
	}
	if role == domain.RoleEngineer && !engineerAssignedToOrder(order, actorID) {
		return nil, fmt.Errorf("%w: заказ назначен другому инженеру", ErrForbidden)
	}

	order.Status = domain.OrderStatusReady
	comment = strings.TrimSpace(comment)
	if comment == "" {
		comment = "Заказ завершён"
	}
	if len(comment) > maxCommentLength {
		return nil, invalid("комментарий слишком длинный")
	}

	history := s.history(order.ID, actorID, order.Status, comment)
	if err := s.orders.UpdateWithHistory(ctx, order, history); err != nil {
		return nil, mapRepositoryError(err)
	}
	return s.findOrder(ctx, order.ID)
}

// Cancel — отмена заказа.
func (s *OrderService) Cancel(
	ctx context.Context,
	actorID uuid.UUID,
	role domain.Role,
	orderID uuid.UUID,
	comment string,
) (*domain.Order, error) {
	if role != domain.RoleClient && role != domain.RoleManager && role != domain.RoleAdmin {
		return nil, fmt.Errorf("%w: отменить заказ может клиент или менеджер", ErrForbidden)
	}

	order, err := s.findOrder(ctx, orderID)
	if err != nil {
		return nil, err
	}
	if order.Status != domain.OrderStatusNew && order.Status != domain.OrderStatusInProgress {
		return nil, conflict("заказ уже нельзя отменить")
	}
	if order.PaymentStatus == domain.PaymentStatusPaid {
		return nil, conflict("оплаченный заказ нельзя отменить без возврата")
	}
	if role == domain.RoleClient {
		if order.ClientID == nil || *order.ClientID != actorID {
			return nil, fmt.Errorf("%w: заказ принадлежит другому клиенту", ErrForbidden)
		}
		if order.Status != domain.OrderStatusNew {
			return nil, fmt.Errorf("%w: клиент может отменить только новый заказ", ErrForbidden)
		}
	}

	order.Status = domain.OrderStatusReturnToClient
	comment = strings.TrimSpace(comment)
	if comment == "" {
		comment = "Заказ отменён"
	}
	if len(comment) > maxCommentLength {
		return nil, invalid("комментарий слишком длинный")
	}

	history := s.history(order.ID, actorID, order.Status, comment)
	if err := s.orders.UpdateWithHistory(ctx, order, history); err != nil {
		return nil, mapRepositoryError(err)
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
	if order.Status == domain.OrderStatusCanceled {
		return nil, conflict("нельзя подтвердить оплату отменённого заказа")
	}
	if order.PaymentStatus == domain.PaymentStatusRefunded {
		return nil, conflict("нельзя подтвердить оплату возвращённого заказа")
	}
	if order.PaymentStatus == domain.PaymentStatusPaid {
		return order, nil
	}
	for _, task := range order.Tasks {
		if task.Status == domain.TaskStatusCanceled {
			continue
		}
		if task.Status != domain.TaskStatusDone {
			return nil, conflict("нельзя подтвердить оплату: не все задачи выполнены")
		}
	}
	if err := s.assignSoldEquipment(ctx, order, order.Products); err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	order.PaymentStatus = domain.PaymentStatusPaid
	order.PaidAt = &now
	if err := s.orders.Update(ctx, order); err != nil {
		return nil, mapRepositoryError(err)
	}
	if err := s.recordEvent(
		ctx, order, actorID, "payment_confirmed",
		fmt.Sprintf("Оплата подтверждена: %.2f %s, способ — %s", order.TotalPrice, order.Currency, order.PaymentMethod),
	); err != nil {
		return nil, err
	}
	return s.findOrder(ctx, order.ID)
}

// ClaimForProcessing — менеджер берёт заказ на оформление.
//
// Менеджер становится ответственным за заказ (manager_id), но статус заказа
// остаётся «Новый»: оформление — это управленческий этап, а не работа инженера.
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
	if order.Status != domain.OrderStatusNew {
		return nil, conflict("заказ уже вышел из статуса «Новый»")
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
	if len(inputs) > maxOrderItems {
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
) error {
	if len(products) == 0 {
		return nil
	}
	if order.ClientID == nil {
		return invalid("для продажи оборудования выберите клиента")
	}
	if s.clientItems == nil {
		return fmt.Errorf("client equipment repository is not configured")
	}
	for index := range products {
		if products[index].EquipmentID == nil {
			continue
		}
		equipment, err := s.equipmentForSale(ctx, *products[index].EquipmentID)
		if err != nil {
			return err
		}
		links, _, err := s.clientItems.List(ctx, repository.ClientEquipmentFilter{
			EquipmentID: products[index].EquipmentID,
			Page:        repository.Page{Limit: 1},
		})
		if err != nil {
			return mapRepositoryError(err)
		}
		if len(links) > 0 {
			link := links[0]
			link.ClientID = order.ClientID
			link.ClientName = ""
			link.ClientPhone = ""
			if err := s.clientItems.Update(ctx, &link); err != nil {
				return mapRepositoryError(err)
			}
		} else {
			if equipment.Barcode == nil || strings.TrimSpace(*equipment.Barcode) == "" {
				return invalid("у оборудования нет штрихкода для привязки к клиенту")
			}
			link := &domain.ClientEquipment{
				Name:        equipment.Name,
				Barcode:     *equipment.Barcode,
				EquipmentID: equipment.ID,
				ClientID:    order.ClientID,
			}
			if err := s.clientItems.Create(ctx, link); err != nil {
				return mapRepositoryError(err)
			}
		}
		equipment.OwnerType = domain.EquipmentOwnerClient
		if err := s.equipment.Update(ctx, equipment); err != nil {
			return mapRepositoryError(err)
		}
	}
	return nil
}

func (s *OrderService) buildItems(
	ctx context.Context,
	orderID uuid.UUID,
	inputs []CreateOrderItemInput,
) ([]domain.OrderItem, float64, string, error) {
	if len(inputs) == 0 {
		return nil, 0, "", invalid("заказ должен содержать хотя бы одну услугу")
	}
	if len(inputs) > maxOrderItems {
		return nil, 0, "", invalid("слишком много позиций в заказе")
	}

	items := make([]domain.OrderItem, 0, len(inputs))
	serviceCache := make(map[uuid.UUID]*domain.Service, len(inputs))
	var total float64
	currency := ""

	for index, input := range inputs {
		if input.Quantity < 1 || input.Quantity > maxItemQuantity {
			return nil, 0, "", invalid("количество должно быть от 1 до %d", maxItemQuantity)
		}

		service, exists := serviceCache[input.ServiceID]
		if !exists {
			loaded, err := s.services.FindByID(ctx, input.ServiceID)
			if errors.Is(err, repository.ErrNotFound) {
				return nil, 0, "", invalid("услуга не найдена")
			}
			if err != nil {
				return nil, 0, "", err
			}
			if !loaded.IsActive {
				return nil, 0, "", invalid("услуга %q недоступна", loaded.Name)
			}
			service = loaded
			serviceCache[input.ServiceID] = service
		}

		selected, unitPrice, err := buildSelectedOptions(service, input.Options)
		if err != nil {
			return nil, 0, "", err
		}
		if unitPrice < 0 {
			return nil, 0, "", invalid("цена услуги не может быть отрицательной")
		}

		itemCurrency := service.Currency
		if itemCurrency == "" {
			itemCurrency = "RUB"
		}
		if currency == "" {
			currency = itemCurrency
		} else if currency != itemCurrency {
			return nil, 0, "", invalid("в заказе нельзя смешивать валюты")
		}

		item := domain.OrderItem{
			OrderID:          orderID,
			ServiceID:        service.ID,
			ServiceName:      service.Name,
			TechnicalDocURL:  service.TechnicalDocURL,
			Options:          selected,
			Quantity:         input.Quantity,
			Comment:          strings.TrimSpace(input.Comment),
			UnitPrice:        unitPrice,
			TotalPrice:       unitPrice * float64(input.Quantity),
			InitialUnitPrice: unitPrice,
			Position:         index,
		}
		items = append(items, item)
		total += item.TotalPrice
	}

	return items, total, currency, nil
}

func buildSelectedOptions(
	service *domain.Service,
	values map[string]string,
) (domain.SelectedOptions, float64, error) {
	definitions := make(map[string]domain.ServiceOption, len(service.Options))
	for _, option := range service.Options {
		definitions[option.Key] = option
	}

	for key := range values {
		if _, exists := definitions[key]; !exists {
			return nil, 0, invalid("неизвестная опция %q", key)
		}
	}

	selected := make(domain.SelectedOptions, 0, len(service.Options))
	unitPrice := service.BasePrice

	for _, option := range service.Options {
		raw := strings.TrimSpace(values[option.Key])
		if raw == "" {
			if option.Required {
				return nil, 0, invalid("опция %q обязательна", option.Label)
			}
			continue
		}

		switch option.Type {
		case domain.OptionTypeSelect:
			var selectedChoice *domain.ServiceOptionChoice
			for index := range option.Choices {
				if option.Choices[index].Value == raw {
					selectedChoice = &option.Choices[index]
					break
				}
			}
			if selectedChoice == nil {
				return nil, 0, invalid("недопустимое значение опции %q", option.Label)
			}
			unitPrice += selectedChoice.PriceDelta
			selected = append(selected, domain.SelectedOption{
				Key:        option.Key,
				Label:      option.Label,
				Value:      selectedChoice.Value,
				ValueLabel: selectedChoice.Label,
				PriceDelta: selectedChoice.PriceDelta,
			})

		case domain.OptionTypeBoolean:
			booleanValue, err := strconv.ParseBool(raw)
			if err != nil {
				return nil, 0, invalid("опция %q должна быть true или false", option.Label)
			}
			value, label := "false", "Нет"
			if booleanValue {
				value, label = "true", "Да"
			}
			selected = append(selected, domain.SelectedOption{
				Key:        option.Key,
				Label:      option.Label,
				Value:      value,
				ValueLabel: label,
			})

		case domain.OptionTypeNumber:
			if _, err := strconv.ParseFloat(raw, 64); err != nil {
				return nil, 0, invalid("опция %q должна быть числом", option.Label)
			}
			selected = append(selected, domain.SelectedOption{
				Key:        option.Key,
				Label:      option.Label,
				Value:      raw,
				ValueLabel: raw,
			})

		case domain.OptionTypeText:
			selected = append(selected, domain.SelectedOption{
				Key:        option.Key,
				Label:      option.Label,
				Value:      raw,
				ValueLabel: raw,
			})

		default:
			return nil, 0, invalid("опция %q имеет неизвестный тип", option.Label)
		}
	}

	return selected, unitPrice, nil
}

func (s *OrderService) ensureCompetent(ctx context.Context, engineerID uuid.UUID, items []domain.OrderItem) error {
	serviceIDs, err := s.competencies.ListServiceIDs(ctx, engineerID)
	if err != nil {
		return mapRepositoryError(err)
	}
	allowed := make(map[uuid.UUID]struct{}, len(serviceIDs))
	for _, serviceID := range serviceIDs {
		allowed[serviceID] = struct{}{}
	}
	for _, item := range items {
		if _, ok := allowed[item.ServiceID]; !ok {
			return fmt.Errorf("%w: инженер не компетентен по услуге из заказа", ErrForbidden)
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
