package domain

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Product — комплектующая картриджа.
type Product struct {
	ID uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`

	Barcode         string  `gorm:"size:13;not null;uniqueIndex" json:"barcode"`
	Name            string  `gorm:"size:200;not null;index" json:"name"`
	Price           float64 `gorm:"type:numeric(12,2);not null;default:0" json:"price"`
	Unit            string  `gorm:"size:30;not null;default:'шт'" json:"unit"`
	Manufacturer    string  `gorm:"size:200;index" json:"manufacturer"`
	Vendor          string  `gorm:"size:200;index" json:"vendor"`
	ExternalID      string  `gorm:"column:external_id;type:text;not null;default:''" json:"external_id"`
	ExternalBarcode string  `gorm:"column:external_barcode;type:text;not null;default:''" json:"external_barcode"`
	Attributes      JSONB   `gorm:"type:jsonb;not null;default:'{}'" json:"attributes"`

	ProductTypeID *uint64      `gorm:"index" json:"product_type_id,omitempty"`
	ProductType   *ProductType `gorm:"foreignKey:ProductTypeID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;" json:"product_type,omitempty"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// BeforeCreate назначает UUID, если он не задан явно.
func (c *Product) BeforeCreate(*gorm.DB) error {
	if c.ID == uuid.Nil {
		c.ID = uuid.New()
	}
	return nil
}
