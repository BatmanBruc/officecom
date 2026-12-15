package domain

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// ReturnTargetType — что именно возвращается: задача или товар заказа.
type ReturnTargetType string

const (
	ReturnTargetTask    ReturnTargetType = "task"
	ReturnTargetProduct ReturnTargetType = "product"
)

// Valid проверяет допустимость типа цели возврата.
func (t ReturnTargetType) Valid() bool {
	return t == ReturnTargetTask || t == ReturnTargetProduct
}

// OrderReturn — отдельная сущность возврата по заказу.
//
// Возврат может быть неокончательным (товар можно заменить): в этом случае
// сумма из заказа не вычитается. Вычитание выполняется только при Final=true.
type OrderReturn struct {
	ID      uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	OrderID uuid.UUID `gorm:"type:uuid;not null;index" json:"order_id"`
	Order   *Order    `gorm:"foreignKey:OrderID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"-"`

	TargetType     ReturnTargetType `gorm:"type:varchar(20);not null;index" json:"target_type"`
	TaskID         *uuid.UUID       `gorm:"type:uuid;index" json:"task_id,omitempty"`
	OrderProductID *uuid.UUID       `gorm:"type:uuid;index" json:"order_product_id,omitempty"`

	Reason string  `gorm:"type:text;not null;default:''" json:"reason"`
	Final  bool    `gorm:"not null;default:false" json:"final"`
	Amount float64 `gorm:"type:numeric(12,2);not null;default:0" json:"amount"`

	CreatedByID *uuid.UUID `gorm:"type:uuid;index" json:"created_by_id,omitempty"`
	CreatedBy   *User      `gorm:"foreignKey:CreatedByID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;" json:"created_by,omitempty"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName фиксирует имя таблицы.
func (OrderReturn) TableName() string {
	return "order_returns"
}

// BeforeCreate назначает UUID.
func (r *OrderReturn) BeforeCreate(*gorm.DB) error {
	if r.ID == uuid.Nil {
		r.ID = uuid.New()
	}
	return nil
}
