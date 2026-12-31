package domain

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// OrderExtraCharge — дополнительная сумма к итогу заказа с комментарием.
type OrderExtraCharge struct {
	ID      uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	OrderID uuid.UUID `gorm:"type:uuid;not null;index" json:"order_id"`
	Amount  float64   `gorm:"type:numeric(12,2);not null;check:amount > 0" json:"amount"`
	Comment string    `gorm:"type:text;not null;default:''" json:"comment"`

	CreatedByID *uuid.UUID `gorm:"type:uuid;index" json:"created_by_id,omitempty"`
	CreatedBy   *User      `gorm:"foreignKey:CreatedByID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;" json:"created_by,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
}

// TableName фиксирует имя таблицы.
func (OrderExtraCharge) TableName() string {
	return "order_extra_charges"
}

// BeforeCreate назначает UUID.
func (c *OrderExtraCharge) BeforeCreate(*gorm.DB) error {
	if c.ID == uuid.Nil {
		c.ID = uuid.New()
	}
	return nil
}
