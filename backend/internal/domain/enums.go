package domain

// Role — роль пользователя в системе.
type Role string

const (
	RoleClient   Role = "client"
	RoleEngineer Role = "engineer"
	RoleManager  Role = "manager"
	RoleAdmin    Role = "admin"
)

// Valid сообщает, поддерживается ли роль.
func (r Role) Valid() bool {
	switch r {
	case RoleClient, RoleEngineer, RoleManager, RoleAdmin:
		return true
	default:
		return false
	}
}

// OrderStatus — жизненный цикл заказа.
type OrderStatus string

const (
	OrderStatusNew              OrderStatus = "new"                // 1
	OrderStatusReadyForWork     OrderStatus = "ready_for_work"     // 3
	OrderStatusWaiting          OrderStatus = "waiting"            // 4
	OrderStatusReturnToClient   OrderStatus = "return_to_client"   // 5
	OrderStatusIssued           OrderStatus = "issued"             // 6
	OrderStatusReady            OrderStatus = "ready"              // 7
	OrderStatusReturnFromClient OrderStatus = "return_from_client" // 8
	OrderStatusInWork           OrderStatus = "in_work"            // 9

	// Алиасы прежних статусов для совместимости существующих сценариев.
	OrderStatusInProgress = OrderStatusInWork
	OrderStatusCompleted  = OrderStatusReady
	OrderStatusCanceled   = OrderStatusReturnToClient
)

// Code возвращает числовой код статуса.
func (s OrderStatus) Code() int {
	switch s {
	case OrderStatusNew:
		return 1
	case OrderStatusReadyForWork:
		return 3
	case OrderStatusWaiting:
		return 4
	case OrderStatusReturnToClient:
		return 5
	case OrderStatusIssued:
		return 6
	case OrderStatusReady:
		return 7
	case OrderStatusReturnFromClient:
		return 8
	case OrderStatusInWork:
		return 9
	default:
		return 0
	}
}

// Label возвращает человекочитаемое название статуса.
func (s OrderStatus) Label() string {
	switch s {
	case OrderStatusNew:
		return "Новый"
	case OrderStatusReadyForWork:
		return "Готов к работе"
	case OrderStatusWaiting:
		return "Ожидает"
	case OrderStatusReturnToClient:
		return "Возврат клиенту"
	case OrderStatusIssued:
		return "Отдан"
	case OrderStatusReady:
		return "Готов"
	case OrderStatusReturnFromClient:
		return "Возврат от клиента"
	case OrderStatusInWork:
		return "В работе"
	default:
		return ""
	}
}

// OrderStatusByCode возвращает статус по числовому коду.
func OrderStatusByCode(code int) (OrderStatus, bool) {
	statuses := []OrderStatus{
		OrderStatusNew,
		OrderStatusReadyForWork,
		OrderStatusWaiting,
		OrderStatusReturnToClient,
		OrderStatusIssued,
		OrderStatusReady,
		OrderStatusReturnFromClient,
		OrderStatusInWork,
	}
	for _, status := range statuses {
		if status.Code() == code {
			return status, true
		}
	}
	return "", false
}

// Valid сообщает, поддерживается ли статус.
func (s OrderStatus) Valid() bool {
	return s.Code() != 0
}

// CanTransitionTo проверяет допустимость перехода между статусами.
func (s OrderStatus) CanTransitionTo(next OrderStatus) bool {
	switch s {
	case OrderStatusNew:
		return next == OrderStatusReadyForWork ||
			next == OrderStatusWaiting ||
			next == OrderStatusInWork ||
			next == OrderStatusReturnToClient
	case OrderStatusReadyForWork:
		return next == OrderStatusWaiting ||
			next == OrderStatusInWork ||
			next == OrderStatusReturnToClient
	case OrderStatusWaiting:
		return next == OrderStatusReadyForWork ||
			next == OrderStatusInWork ||
			next == OrderStatusReturnToClient
	case OrderStatusInWork:
		return next == OrderStatusReady ||
			next == OrderStatusWaiting ||
			next == OrderStatusReturnToClient
	case OrderStatusReady:
		return next == OrderStatusIssued
	case OrderStatusIssued:
		return next == OrderStatusReturnFromClient
	case OrderStatusReturnFromClient:
		return next == OrderStatusReadyForWork ||
			next == OrderStatusWaiting ||
			next == OrderStatusInWork
	default:
		return false
	}
}

// PaymentStatus — состояние оплаты заказа (не зависит от статуса работ).
type PaymentStatus string

const (
	PaymentStatusUnpaid   PaymentStatus = "unpaid"
	PaymentStatusPaid     PaymentStatus = "paid"
	PaymentStatusRefunded PaymentStatus = "refunded"
)

// Valid сообщает, поддерживается ли статус оплаты.
func (s PaymentStatus) Valid() bool {
	switch s {
	case PaymentStatusUnpaid, PaymentStatusPaid, PaymentStatusRefunded:
		return true
	default:
		return false
	}
}

// PaymentMethod — способ оплаты.
type PaymentMethod string

const (
	PaymentMethodCash   PaymentMethod = "cash"
	PaymentMethodOnline PaymentMethod = "online"
)

// Valid сообщает, поддерживается ли способ оплаты.
func (m PaymentMethod) Valid() bool {
	switch m {
	case PaymentMethodCash, PaymentMethodOnline:
		return true
	default:
		return false
	}
}

// FulfillmentType — способ получения услуги.
type FulfillmentType string

const (
	FulfillmentPickup   FulfillmentType = "pickup"
	FulfillmentRemote   FulfillmentType = "remote"
	FulfillmentDelivery FulfillmentType = "delivery"
)

// Valid сообщает, поддерживается ли способ получения.
func (f FulfillmentType) Valid() bool {
	switch f {
	case FulfillmentPickup, FulfillmentRemote, FulfillmentDelivery:
		return true
	default:
		return false
	}
}

// RequiresAddress сообщает, обязателен ли адрес для способа получения.
func (f FulfillmentType) RequiresAddress() bool {
	return f == FulfillmentDelivery
}
