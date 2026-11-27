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
	Options   map[string]string
	Quantity  int
}

// CreateOrderInput — входные данные создания заказа.
type CreateOrderInput struct {
	ActorID   uuid.UUID
	ActorRole domain.Role

	ClientID   *uuid.UUID
	EngineerID *uuid.UUID
	Items      []CreateOrderItemInput

	ContactName     string
	ContactPhone    string
	FulfillmentType domain.FulfillmentType
	Address         string
	Comment         string
	IsAsap          bool
	DueDate         *time.Time
	PaymentMethod   domain.PaymentMethod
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
	Page       repository.Page
}

// OrderService — бизнес-логика заказов.
type OrderService struct {
	orders       repository.OrderRepository
	users        repository.UserRepository
	services     repository.ServiceRepository
	competencies repository.CompetencyRepository
}

// NewOrderService создаёт сервис заказов.
func NewOrderService(
	orders repository.OrderRepository,
	users repository.UserRepository,
	services repository.ServiceRepository,
	competencies repository.CompetencyRepository,
) *OrderService {
	return &OrderService{
		orders:       orders,
		users:        users,
		services:     services,
		competencies: competencies,
	}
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

	if order.ContactName == "" || len(order.ContactName) > maxContactNameLen {
		return nil, invalid("контактное лицо обязательно")
	}
	if err := validatePhone(order.ContactPhone); err != nil {
		return nil, err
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

	items, total, currency, err := s.buildItems(ctx, order.ID, input.Items)
	if err != nil {
		return nil, err
	}
	order.Items = items
	order.TotalPrice = total
	order.Currency = currency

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
		Page:      input.Page,
	}

	switch input.ActorRole {
	case domain.RoleClient:
		filter.ClientID = &input.ActorID
	case domain.RoleEngineer:
		filter.EngineerID = &input.ActorID
	case domain.RoleManager, domain.RoleAdmin:
		filter.ClientID = input.ClientID
		filter.EngineerID = input.EngineerID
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
		if order.EngineerID != nil && *order.EngineerID == actorID {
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
	order.Status = domain.OrderStatusInProgress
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
	if role == domain.RoleEngineer && (order.EngineerID == nil || *order.EngineerID != actorID) {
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
	if role == domain.RoleEngineer && (order.EngineerID == nil || *order.EngineerID != actorID) {
		return nil, fmt.Errorf("%w: заказ назначен другому инженеру", ErrForbidden)
	}

	order.Status = domain.OrderStatusCompleted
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

	order.Status = domain.OrderStatusCanceled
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

	now := time.Now().UTC()
	order.PaymentStatus = domain.PaymentStatusPaid
	order.PaidAt = &now
	if err := s.orders.Update(ctx, order); err != nil {
		return nil, mapRepositoryError(err)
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
		if input.ClientID == nil {
			return nil, nil, nil, invalid("для менеджера обязателен client_id")
		}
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

func (s *OrderService) buildItems(
	ctx context.Context,
	orderID uuid.UUID,
	inputs []CreateOrderItemInput,
) ([]domain.OrderItem, int64, string, error) {
	if len(inputs) == 0 {
		return nil, 0, "", invalid("заказ должен содержать хотя бы одну услугу")
	}
	if len(inputs) > maxOrderItems {
		return nil, 0, "", invalid("слишком много позиций в заказе")
	}

	items := make([]domain.OrderItem, 0, len(inputs))
	serviceCache := make(map[uuid.UUID]*domain.Service, len(inputs))
	var total int64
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
			OrderID:         orderID,
			ServiceID:       service.ID,
			ServiceName:     service.Name,
			TechnicalDocURL: service.TechnicalDocURL,
			Options:         selected,
			Quantity:        input.Quantity,
			UnitPrice:       unitPrice,
			TotalPrice:      unitPrice * int64(input.Quantity),
			Position:        index,
		}
		items = append(items, item)
		total += item.TotalPrice
	}

	return items, total, currency, nil
}

func buildSelectedOptions(
	service *domain.Service,
	values map[string]string,
) (domain.SelectedOptions, int64, error) {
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
