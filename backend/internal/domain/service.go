package domain

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Service — услуга каталога (например, заправка картриджа).
//
// У услуги может быть произвольное число опций (модель, цвет, объём и т.п.).
// Они хранятся в JSONB-поле Options и не являются отдельной таблицей.
type Service struct {
	ID              uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	Slug            string    `gorm:"size:80;not null;uniqueIndex" json:"slug"`
	Name            string    `gorm:"size:200;not null" json:"name"`
	Description     string    `gorm:"type:text" json:"description"`
	TechnicalDocURL string    `gorm:"size:500" json:"technical_doc_url"`
	ExternalID      string    `gorm:"column:external_id;type:text;not null;default:''" json:"external_id"`

	// BasePrice — базовая цена в рублях.
	BasePrice float64 `gorm:"type:numeric(12,2);not null;default:0" json:"base_price"`
	// WithoutPrice — цена не задана и определяется при оформлении.
	WithoutPrice bool   `gorm:"not null;default:false" json:"without_price"`
	Currency     string `gorm:"size:3;not null;default:'RUB'" json:"currency"`

	// EquipmentTypeID — тип оборудования, которое требуется прикрепить к задаче.
	EquipmentTypeID *uint64        `gorm:"index" json:"equipment_type_id,omitempty"`
	EquipmentType   *EquipmentType `gorm:"foreignKey:EquipmentTypeID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;" json:"equipment_type,omitempty"`

	// Options — схема опций услуги. Пример:
	//   [{"key":"model","label":"Модель","type":"select","required":true,
	//     "choices":[{"value":"hp-ce285a","label":"HP CE285A","price_delta":0}]}]
	Options ServiceOptions `gorm:"type:jsonb;not null;default:'[]'" json:"options"`

	IsActive  bool `gorm:"not null;default:true;index" json:"is_active"`
	SortOrder int  `gorm:"not null;default:0" json:"sort_order"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// BeforeSave валидирует схему опций перед записью услуги.
func (s *Service) BeforeSave(*gorm.DB) error {
	return s.Options.Validate()
}

// BeforeCreate назначает UUID, если он не задан явно.
func (s *Service) BeforeCreate(*gorm.DB) error {
	if s.ID == uuid.Nil {
		s.ID = uuid.New()
	}
	return nil
}
