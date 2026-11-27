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
	OrderStatusNew        OrderStatus = "new"
	OrderStatusInProgress OrderStatus = "in_progress"
	OrderStatusCompleted  OrderStatus = "completed"
	OrderStatusCanceled   OrderStatus = "canceled"
)

// Valid сообщает, поддерживается ли статус.
func (s OrderStatus) Valid() bool {
	switch s {
	case OrderStatusNew, OrderStatusInProgress, OrderStatusCompleted, OrderStatusCanceled:
		return true
	default:
		return false
	}
}

// CanTransitionTo проверяет допустимость перехода между статусами.
func (s OrderStatus) CanTransitionTo(next OrderStatus) bool {
	switch s {
	case OrderStatusNew:
		return next == OrderStatusInProgress || next == OrderStatusCanceled
	case OrderStatusInProgress:
		return next == OrderStatusCompleted || next == OrderStatusCanceled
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
