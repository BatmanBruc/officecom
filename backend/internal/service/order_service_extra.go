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

// UpdateOrderInput — частичное редактирование заказа.
//
// Состав корзины заменяется целиком через Items (только менеджер/администратор).
// Статус меняется только отдельными действиями.
type UpdateOrderInput struct {
	ActorID   uuid.UUID
	ActorRole domain.Role
	OrderID   uuid.UUID

	ClientID           *uuid.UUID
	Items              *[]CreateOrderItemInput
	Equipment          *[]OrderEquipmentInput
	ContactName        *string
	ContactPhone       *string
	FulfillmentType    *domain.FulfillmentType
	Address            *string
	Comment            *string
	IsAsap             *bool
	WorkStartDate      *time.Time
	ClearWorkStartDate bool
	DueDate            *time.Time
	ClearDueDate       bool
}

// Update изменяет служебные поля заказа.
//
// Менеджер и администратор могут менять контакты, получение, комментарий,
// срочность и дату. Инженер заказ не редактирует — только просматривает.
func (s *OrderService) Update(ctx context.Context, input UpdateOrderInput) (*domain.Order, error) {
	switch input.ActorRole {
	case domain.RoleManager, domain.RoleAdmin:
	case domain.RoleEngineer:
		return nil, fmt.Errorf("%w: инженер не может изменять заказ", ErrForbidden)
	default:
		return nil, fmt.Errorf("%w: редактировать заказ может менеджер", ErrForbidden)
	}

	if input.ClientID == nil && input.Items == nil && input.Equipment == nil &&
		input.ContactName == nil && input.ContactPhone == nil &&
		input.FulfillmentType == nil && input.Address == nil &&
		input.Comment == nil && input.IsAsap == nil &&
		input.WorkStartDate == nil && !input.ClearWorkStartDate &&
		input.DueDate == nil && !input.ClearDueDate {
		return nil, invalid("нет полей для изменения")
	}

	order, err := s.findOrder(ctx, input.OrderID)
	if err != nil {
		return nil, err
	}
	if order.Status == domain.OrderStatusCompleted {
		return nil, conflict("нельзя редактировать завершённый заказ")
	}
	if input.ClientID != nil {
		client, err := s.users.FindByID(ctx, *input.ClientID)
		if errors.Is(err, repository.ErrNotFound) {
			return nil, invalid("клиент не найден")
		}
		if err != nil {
			return nil, mapRepositoryError(err)
		}
		if client.Role != domain.RoleClient || !client.IsActive {
			return nil, invalid("client_id должен указывать на активного клиента")
		}
		order.ClientID = input.ClientID
	}

	if input.ContactName != nil {
		name := strings.TrimSpace(*input.ContactName)
		if len(name) > maxContactNameLen {
			return nil, invalid("контактное лицо слишком длинное")
		}
		// Пустое имя в заказе заменяем именем из профиля клиента.
		order.ContactName = name
		if name == "" {
			if err := s.fillContactFromClient(ctx, order); err != nil {
				return nil, err
			}
		}
	}

	if input.ContactPhone != nil {
		phone := strings.TrimSpace(*input.ContactPhone)
		if phone == "" {
			// Пустой телефон в заказе заменяем номером из профиля клиента.
			if err := s.fillContactFromClient(ctx, order); err != nil {
				return nil, err
			}
		} else {
			if err := validatePhone(phone); err != nil {
				return nil, err
			}
			order.ContactPhone = phone
		}
	}

	if input.FulfillmentType != nil {
		if !input.FulfillmentType.Valid() {
			return nil, invalid("неподдерживаемый способ получения %q", *input.FulfillmentType)
		}
		order.FulfillmentType = *input.FulfillmentType
		if order.FulfillmentType != domain.FulfillmentDelivery {
			order.Address = ""
		}
	}

	if input.Address != nil {
		order.Address = strings.TrimSpace(*input.Address)
	}
	if order.FulfillmentType != domain.FulfillmentDelivery {
		order.Address = ""
	}
	if order.FulfillmentType == domain.FulfillmentDelivery && order.Address == "" {
		return nil, invalid("для доставки обязателен адрес")
	}

	if input.Comment != nil {
		comment := strings.TrimSpace(*input.Comment)
		if len(comment) > maxCommentLength {
			return nil, invalid("комментарий слишком длинный")
		}
		order.Comment = comment
	}

	if input.IsAsap != nil {
		order.IsAsap = *input.IsAsap
		if order.IsAsap {
			order.DueDate = nil
		}
	}

	if input.ClearDueDate {
		order.DueDate = nil
	}
	if input.DueDate != nil {
		due := input.DueDate.UTC()
		if due.Before(time.Now().UTC().Add(-time.Minute)) {
			return nil, invalid("дата выполнения не может быть в прошлом")
		}
		order.DueDate = &due
	}

	if input.ClearWorkStartDate {
		order.WorkStartDate = nil
	}
	if input.WorkStartDate != nil {
		order.WorkStartDate = normalizeOrderDate(input.WorkStartDate)
	}

	itemsChanged := false
	if input.Items != nil {
		items, _, currency, err := s.buildItems(ctx, order.ID, *input.Items)
		if err != nil {
			return nil, err
		}
		if order.EngineerID != nil {
			if err := s.ensureCompetent(ctx, *order.EngineerID, order.Tasks); err != nil {
				return nil, err
			}
		}
		order.Items = items
		order.Currency = currency
		itemsChanged = true
	}

	equipmentChanged := false
	if input.Equipment != nil {
		equipment, err := buildEquipment(*input.Equipment)
		if err != nil {
			return nil, err
		}
		order.Equipment = equipment
		equipmentChanged = true
	}

	if itemsChanged {
		if err := s.orders.UpdateWithItems(ctx, order); err != nil {
			return nil, mapRepositoryError(err)
		}
		if err := s.recordEvent(
			ctx, order, input.ActorID, "items_updated", "Изменён состав услуг заказа",
		); err != nil {
			return nil, err
		}
		if err := syncOrderWorkStatus(ctx, s.orders, order.ID, input.ActorID); err != nil {
			return nil, err
		}
	}
	if equipmentChanged {
		if err := s.orders.UpdateEquipment(ctx, order); err != nil {
			return nil, mapRepositoryError(err)
		}
		if err := s.recordEvent(
			ctx, order, input.ActorID, "equipment_updated", "Изменён состав оборудования заказа",
		); err != nil {
			return nil, err
		}
	}
	if !itemsChanged && !equipmentChanged {
		if err := s.orders.Update(ctx, order); err != nil {
			return nil, mapRepositoryError(err)
		}
	}
	return s.findOrder(ctx, order.ID)
}

// PublicOrder — безопасное представление заказа для публичной ссылки.
type PublicOrder struct {
	ID              uuid.UUID                  `json:"id"`
	Status          domain.OrderStatus         `json:"status"`
	StatusCode      int                        `json:"status_code"`
	Items           []PublicOrderItem          `json:"items"`
	Tasks           []PublicOrderTask          `json:"tasks"`
	ManagerPhone    *string                    `json:"manager_phone"`
	FulfillmentType domain.FulfillmentType     `json:"fulfillment_type"`
	Address         string                     `json:"address"`
	DueDate         *time.Time                 `json:"due_date"`
	TotalPrice      float64                    `json:"total_price"`
	Currency        string                     `json:"currency"`
	PaymentStatus   domain.PaymentStatus       `json:"payment_status"`
	PaidAmount      float64                    `json:"paid_amount"`
	RefundedAmount  float64                    `json:"refunded_amount"`
	Payments        []PublicOrderPayment       `json:"payments"`
	StatusHistory   []PublicOrderStatusHistory `json:"status_history"`
	CreatedAt       time.Time                  `json:"created_at"`
}

// PublicOrderPayment — платёж или возврат в публичной карточке заказа.
type PublicOrderPayment struct {
	ID        uuid.UUID                   `json:"id"`
	Kind      domain.PaymentOperationKind `json:"kind"`
	Amount    float64                     `json:"amount"`
	Method    string                      `json:"method"`
	Comment   string                      `json:"comment"`
	CreatedAt time.Time                   `json:"created_at"`
}

// PublicOrderItem — позиция публичной карточки без служебных ID.
type PublicOrderItem struct {
	ID              uuid.UUID              `json:"id"`
	ServiceName     string                 `json:"service_name"`
	TechnicalDocURL string                 `json:"technical_doc_url"`
	Options         domain.SelectedOptions `json:"options"`
	Quantity        int                    `json:"quantity"`
	UnitPrice       float64                `json:"unit_price"`
	TotalPrice      float64                `json:"total_price"`
}

// PublicOrderTask — задача в публичной карточке без служебных данных.
type PublicOrderTask struct {
	ID             uuid.UUID         `json:"id"`
	TaskTypeName   string            `json:"task_type_name"`
	Status         domain.TaskStatus `json:"status"`
	ServiceNames   []string          `json:"service_names"`
	EquipmentNames []string          `json:"equipment_names"`
	TotalPrice     float64           `json:"total_price"`
}

// PublicOrderStatusHistory — событие статуса без автора.
type PublicOrderStatusHistory struct {
	ID        uint               `json:"id"`
	Status    domain.OrderStatus `json:"status"`
	Comment   string             `json:"comment"`
	CreatedAt time.Time          `json:"created_at"`
}

// GetPublic возвращает заказ по публичному токену без персональных данных
// клиента и инженера; для связи отдаётся только телефон менеджера.
func (s *OrderService) GetPublic(ctx context.Context, token string) (*PublicOrder, error) {
	token = strings.TrimSpace(token)
	if token == "" {
		return nil, ErrNotFound
	}

	order, err := s.orders.FindByPublicToken(ctx, token)
	if err != nil {
		return nil, mapRepositoryError(err)
	}

	items := make([]PublicOrderItem, 0, len(order.Items))
	for _, item := range order.Items {
		items = append(items, PublicOrderItem{
			ID:              item.ID,
			ServiceName:     item.ServiceName,
			TechnicalDocURL: item.TechnicalDocURL,
			Options:         item.Options,
			Quantity:        item.Quantity,
			UnitPrice:       item.UnitPrice,
			TotalPrice:      item.TotalPrice,
		})
	}

	tasks := make([]PublicOrderTask, 0, len(order.Tasks))
	for _, task := range order.Tasks {
		serviceNames := make([]string, 0, len(task.Services))
		var taskTotal float64
		for _, service := range task.Services {
			serviceNames = append(serviceNames, service.ServiceName)
			taskTotal += service.TotalPrice
		}
		equipmentNames := make([]string, 0, len(task.Equipment))
		for _, equipment := range task.Equipment {
			name := strings.TrimSpace(equipment.EquipmentName)
			if name == "" {
				name = equipment.EquipmentBarcode
			}
			if name != "" {
				equipmentNames = append(equipmentNames, name)
			}
		}
		for _, product := range task.Products {
			if isTonerTaskProduct(product) {
				continue
			}
			taskTotal += product.TotalPrice
		}
		tasks = append(tasks, PublicOrderTask{
			ID:             task.ID,
			TaskTypeName:   task.TaskTypeName,
			Status:         task.Status,
			ServiceNames:   serviceNames,
			EquipmentNames: equipmentNames,
			TotalPrice:     taskTotal,
		})
	}

	history := make([]PublicOrderStatusHistory, 0, len(order.StatusHistory))
	for _, entry := range order.StatusHistory {
		comment := entry.Comment
		// Публичная ссылка не должна раскрывать имя инженера.
		if strings.HasPrefix(comment, "Назначен инженер:") {
			comment = "Назначен исполнитель"
		}
		history = append(history, PublicOrderStatusHistory{
			ID:        entry.ID,
			Status:    entry.Status,
			Comment:   comment,
			CreatedAt: entry.CreatedAt,
		})
	}

	payments := make([]PublicOrderPayment, 0, len(order.Payments))
	for _, operation := range order.Payments {
		payments = append(payments, PublicOrderPayment{
			ID:        operation.ID,
			Kind:      operation.Kind,
			Amount:    operation.Amount,
			Method:    operation.Method,
			Comment:   operation.Comment,
			CreatedAt: operation.CreatedAt,
		})
	}

	var managerPhone *string
	if order.Manager != nil && strings.TrimSpace(order.Manager.Phone) != "" {
		phone := order.Manager.Phone
		managerPhone = &phone
	}

	return &PublicOrder{
		ID:              order.ID,
		Status:          order.Status,
		StatusCode:      order.Status.Code(),
		Items:           items,
		Tasks:           tasks,
		ManagerPhone:    managerPhone,
		FulfillmentType: order.FulfillmentType,
		Address:         order.Address,
		DueDate:         order.DueDate,
		TotalPrice:      order.TotalPrice,
		Currency:        order.Currency,
		PaymentStatus:   order.PaymentStatus,
		PaidAmount:      order.PaidAmount,
		RefundedAmount:  order.RefundedAmount,
		Payments:        payments,
		StatusHistory:   history,
		CreatedAt:       order.CreatedAt,
	}, nil
}
