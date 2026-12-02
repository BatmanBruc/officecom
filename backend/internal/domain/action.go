package domain

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Action — действие при обслуживании картриджа.
type Action struct {
	ID uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`

	Name    string  `gorm:"size:200;not null;index" json:"name"`
	Barcode string  `gorm:"size:13;not null;uniqueIndex" json:"barcode"`
	Price   float64 `gorm:"type:numeric(12,2);not null;default:0" json:"price"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// BeforeCreate назначает UUID, если он не задан явно.
func (a *Action) BeforeCreate(*gorm.DB) error {
	if a.ID == uuid.Nil {
		a.ID = uuid.New()
	}
	return nil
}
