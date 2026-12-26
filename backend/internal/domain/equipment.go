package domain

import (
	"time"
)

type EquipmentOwnerType string

const (
	EquipmentOwnerClient  EquipmentOwnerType = "client"
	EquipmentOwnerCompany EquipmentOwnerType = "company"
)

func (o EquipmentOwnerType) Valid() bool {
	return o == EquipmentOwnerClient || o == EquipmentOwnerCompany
}

type EquipmentFieldScope string

const (
	EquipmentFieldScopeEquipment EquipmentFieldScope = "equipment"
	EquipmentFieldScopeProduct   EquipmentFieldScope = "product"
	EquipmentFieldScopeBoth      EquipmentFieldScope = "both"
)

func (s EquipmentFieldScope) Valid() bool {
	return s == EquipmentFieldScopeEquipment ||
		s == EquipmentFieldScopeProduct ||
		s == EquipmentFieldScopeBoth
}

func (s EquipmentFieldScope) AppliesTo(scope EquipmentFieldScope) bool {
	return s == EquipmentFieldScopeBoth || s == scope
}

// EquipmentType — тип оборудования и его схема полей.
type EquipmentType struct {
	ID          uint64 `gorm:"primaryKey" json:"id"`
	Code        string `gorm:"type:text;not null;uniqueIndex" json:"code"`
	Name        string `gorm:"type:text;not null" json:"name"`
	Description string `gorm:"type:text" json:"description"`
	ExternalID  string `gorm:"column:external_id;type:text;not null;default:''" json:"external_id"`

	Fields []EquipmentTypeField `gorm:"foreignKey:TypeID" json:"fields,omitempty"`

	CreatedAt time.Time `json:"created_at"`
}

// EquipmentTypeField — поле типа оборудования.
type EquipmentTypeField struct {
	ID          uint64              `gorm:"primaryKey" json:"id"`
	TypeID      uint64              `gorm:"not null;index" json:"type_id"`
	FieldKey    string              `gorm:"type:text;not null" json:"field_key"`
	Label       string              `gorm:"type:text;not null" json:"label"`
	DataType    string              `gorm:"type:text;not null" json:"data_type"`
	Scope       EquipmentFieldScope `gorm:"type:text;not null;default:'both'" json:"scope"`
	OptionsKind string              `gorm:"column:options_kind;type:text;not null;default:''" json:"options_kind"`
	Required    bool                `gorm:"not null;default:false" json:"required"`
	AllowCustom bool                `gorm:"not null;default:true" json:"allow_custom"`
	SortOrder   int                 `gorm:"not null;default:0" json:"sort_order"`
	IsActive    bool                `gorm:"not null;default:true" json:"is_active"`

	DependsOnFieldID *uint64 `gorm:"index" json:"depends_on_field_id,omitempty"`

	Options []EquipmentFieldOption `gorm:"foreignKey:FieldID" json:"options,omitempty"`

	CreatedAt time.Time `json:"created_at"`
}

// EquipmentFieldOption — вариант значения поля.
type EquipmentFieldOption struct {
	ID        uint64    `gorm:"primaryKey" json:"id"`
	FieldID   uint64    `gorm:"not null;index" json:"field_id"`
	ParentID  *uint64   `gorm:"index" json:"parent_id,omitempty"`
	Value     string    `gorm:"type:text;not null" json:"value"`
	Label     string    `gorm:"type:text;not null" json:"label"`
	SortOrder int       `gorm:"not null;default:0" json:"sort_order"`
	IsActive  bool      `gorm:"not null;default:true" json:"is_active"`
	Meta      JSONB     `gorm:"type:jsonb;not null;default:'{}'" json:"meta"`
	CreatedAt time.Time `json:"created_at"`
}

// Equipment — конкретная единица оборудования.
type Equipment struct {
	ID         uint64             `gorm:"primaryKey" json:"id"`
	TypeID     uint64             `gorm:"not null;index" json:"type_id"`
	Type       *EquipmentType     `gorm:"foreignKey:TypeID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;" json:"type,omitempty"`
	Name       string             `gorm:"type:text;not null;default:''" json:"name"`
	Barcode    *string            `gorm:"type:text;uniqueIndex" json:"barcode,omitempty"`
	OwnerType  EquipmentOwnerType `gorm:"type:varchar(20);not null;default:'company';index" json:"owner_type"`
	SalePrice  float64            `gorm:"type:numeric(12,2);not null;default:0" json:"sale_price"`
	Attributes JSONB              `gorm:"type:jsonb;not null;default:'{}'" json:"attributes"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName фиксирует имя таблицы (GORM считает equipment неисчисляемым).
func (Equipment) TableName() string {
	return "equipment"
}

// EquipmentExemplar — шаблон характеристик оборудования и товаров.
type EquipmentExemplar struct {
	ID         uint64    `gorm:"primaryKey" json:"id"`
	TypeID     uint64    `gorm:"not null;index" json:"type_id"`
	Name       string    `gorm:"type:text;not null" json:"name"`
	Attributes JSONB     `gorm:"type:jsonb;not null;default:'{}'" json:"attributes"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// TableName фиксирует имя таблицы экземпляров.
func (EquipmentExemplar) TableName() string {
	return "equipment_exemplars"
}
