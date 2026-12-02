package domain

import (
	"time"

	"github.com/google/uuid"
)

// ClientEquipment — оборудование, закреплённое за клиентом.
type ClientEquipment struct {
	ID          uint64     `gorm:"primaryKey" json:"id"`
	Name        string     `gorm:"type:text;not null;default:''" json:"name"`
	Barcode     string     `gorm:"type:text;not null;uniqueIndex" json:"barcode"`
	EquipmentID uint64     `gorm:"not null;index" json:"equipment_id"`
	Equipment   *Equipment `gorm:"foreignKey:EquipmentID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;" json:"equipment,omitempty"`
	ClientID    *uuid.UUID `gorm:"type:uuid;index" json:"client_id,omitempty"`
	Client      *User      `gorm:"foreignKey:ClientID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"client,omitempty"`
	ClientName  string     `gorm:"type:text;not null;default:''" json:"client_name"`
	ClientPhone string     `gorm:"type:text;not null;default:''" json:"client_phone"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName фиксирует имя таблицы.
func (ClientEquipment) TableName() string {
	return "client_equipment"
}
