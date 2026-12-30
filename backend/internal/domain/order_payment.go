package domain

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// PaymentOperationKind — вид финансовой операции по заказу.
type PaymentOperationKind string

const (
	PaymentOperationPayment PaymentOperationKind = "payment"
	PaymentOperationRefund  PaymentOperationKind = "refund"
)

// Valid проверяет допустимость вида операции.
func (k PaymentOperationKind) Valid() bool {
	return k == PaymentOperationPayment || k == PaymentOperationRefund
}

// OrderPaymentOperation — платёж или возврат части суммы по заказу.
type OrderPaymentOperation struct {
	ID      uuid.UUID            `gorm:"type:uuid;primaryKey" json:"id"`
	OrderID uuid.UUID            `gorm:"type:uuid;not null;index" json:"order_id"`
	Kind    PaymentOperationKind `gorm:"type:varchar(20);not null;index" json:"kind"`
	Amount  float64              `gorm:"type:numeric(12,2);not null" json:"amount"`
	Method  string               `gorm:"type:varchar(20);not null;default:'cash'" json:"method"`
	Comment string               `gorm:"type:text;not null;default:''" json:"comment"`

	CreatedByID *uuid.UUID `gorm:"type:uuid;index" json:"created_by_id,omitempty"`
	CreatedBy   *User      `gorm:"foreignKey:CreatedByID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;" json:"created_by,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
}

// TableName фиксирует имя таблицы.
func (OrderPaymentOperation) TableName() string {
	return "order_payment_operations"
}

// BeforeCreate назначает UUID.
func (o *OrderPaymentOperation) BeforeCreate(*gorm.DB) error {
	if o.ID == uuid.Nil {
		o.ID = uuid.New()
	}
	return nil
}
