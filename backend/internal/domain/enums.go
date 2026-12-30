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
	OrderStatusNew       OrderStatus = "new"       // Новый
	OrderStatusFormed    OrderStatus = "formed"    // Оформленный
	OrderStatusReady     OrderStatus = "ready"     // Готов
	OrderStatusCompleted OrderStatus = "completed" // Завершён
)

// Code возвращает числовой код статуса.
func (s OrderStatus) Code() int {
	switch s {
	case OrderStatusNew:
		return 1
	case OrderStatusFormed:
		return 2
	case OrderStatusReady:
		return 3
	case OrderStatusCompleted:
		return 4
	default:
		return 0
	}
}

// Label возвращает человекочитаемое название статуса.
func (s OrderStatus) Label() string {
	switch s {
	case OrderStatusNew:
		return "Новый"
	case OrderStatusFormed:
		return "Оформленный"
	case OrderStatusReady:
		return "Готов"
	case OrderStatusCompleted:
		return "Завершён"
	default:
		return ""
	}
}

// OrderStatusFromExternalCode переводит числовой код внешней системы в
// рабочий статус заказа. Исходный код сохраняется в orders.external_status_code.
func OrderStatusFromExternalCode(code int) (OrderStatus, bool) {
	switch code {
	case 1:
		return OrderStatusNew, true
	case 3, 4, 8, 9:
		return OrderStatusFormed, true
	case 5, 6:
		return OrderStatusCompleted, true
	case 7:
		return OrderStatusReady, true
	default:
		return "", false
	}
}

// Valid сообщает, поддерживается ли статус.
func (s OrderStatus) Valid() bool {
	return s.Code() != 0
}

// CanTransitionTo проверяет допустимость перехода между статусами.
func (s OrderStatus) CanTransitionTo(next OrderStatus) bool {
	switch s {
	case OrderStatusNew:
		return next == OrderStatusFormed
	case OrderStatusFormed:
		return next == OrderStatusReady
	case OrderStatusReady:
		return next == OrderStatusCompleted || next == OrderStatusFormed
	default:
		return false
	}
}

// PaymentStatus — состояние оплаты заказа (не зависит от статуса работ).
type PaymentStatus string

const (
	PaymentStatusUnpaid          PaymentStatus = "unpaid"
	PaymentStatusPartiallyPaid   PaymentStatus = "partially_paid"
	PaymentStatusPaid            PaymentStatus = "paid"
	PaymentStatusPartialRefunded PaymentStatus = "partial_refunded"
	PaymentStatusRefunded        PaymentStatus = "refunded"
)

// Valid сообщает, поддерживается ли статус оплаты.
func (s PaymentStatus) Valid() bool {
	switch s {
	case PaymentStatusUnpaid, PaymentStatusPartiallyPaid, PaymentStatusPaid, PaymentStatusPartialRefunded, PaymentStatusRefunded:
		return true
	default:
		return false
	}
}

// PaymentMethod — способ оплаты.
type PaymentMethod string

const (
	PaymentMethodCash PaymentMethod = "cash"
)

// Valid сообщает, поддерживается ли способ оплаты.
func (m PaymentMethod) Valid() bool {
	switch m {
	case PaymentMethodCash:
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
