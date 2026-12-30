package domain

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// TaskType — шаблон задачи: какие оборудование, услуги и товары нужны.
type TaskType struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	Code        string    `gorm:"type:text;not null;uniqueIndex" json:"code"`
	Name        string    `gorm:"type:text;not null" json:"name"`
	Description string    `gorm:"type:text;not null;default:''" json:"description"`
	IsActive    bool      `gorm:"not null;default:true" json:"is_active"`

	Equipment     []TaskTypeEquipment    `gorm:"foreignKey:TaskTypeID" json:"equipment"`
	ServiceGroups []TaskTypeServiceGroup `gorm:"foreignKey:TaskTypeID" json:"service_groups"`
	Services      []TaskTypeService      `gorm:"foreignKey:TaskTypeID" json:"services"`
	Products      []TaskTypeProduct      `gorm:"foreignKey:TaskTypeID" json:"products"`
	Fields        []TaskTypeField        `gorm:"foreignKey:TaskTypeID" json:"fields"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName фиксирует имя таблицы.
func (TaskType) TableName() string {
	return "task_types"
}

// BeforeCreate назначает UUID.
func (t *TaskType) BeforeCreate(*gorm.DB) error {
	if t.ID == uuid.Nil {
		t.ID = uuid.New()
	}
	return nil
}

// TaskTypeField — кастомное поле формы задачи.
type TaskTypeField struct {
	ID         uuid.UUID             `gorm:"type:uuid;primaryKey" json:"id"`
	TaskTypeID uuid.UUID             `gorm:"type:uuid;not null;index" json:"task_type_id"`
	FieldKey   string                `gorm:"type:text;not null" json:"field_key"`
	Label      string                `gorm:"type:text;not null" json:"label"`
	DataType   string                `gorm:"type:text;not null" json:"data_type"`
	Required   bool                  `gorm:"not null;default:false" json:"required"`
	SortOrder  int                   `gorm:"not null;default:0" json:"sort_order"`
	IsActive   bool                  `gorm:"not null;default:true" json:"is_active"`
	Options    []TaskTypeFieldOption `gorm:"foreignKey:FieldID" json:"options"`
	CreatedAt  time.Time             `json:"created_at"`
	UpdatedAt  time.Time             `json:"updated_at"`
}

// TableName фиксирует имя таблицы.
func (TaskTypeField) TableName() string {
	return "task_type_fields"
}

// BeforeCreate назначает UUID.
func (f *TaskTypeField) BeforeCreate(*gorm.DB) error {
	if f.ID == uuid.Nil {
		f.ID = uuid.New()
	}
	return nil
}

// TaskTypeFieldOption — вариант значения поля задачи.
type TaskTypeFieldOption struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	FieldID   uuid.UUID `gorm:"type:uuid;not null;index" json:"field_id"`
	Value     string    `gorm:"type:text;not null" json:"value"`
	Label     string    `gorm:"type:text;not null" json:"label"`
	SortOrder int       `gorm:"not null;default:0" json:"sort_order"`
	IsActive  bool      `gorm:"not null;default:true" json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
}

// TableName фиксирует имя таблицы.
func (TaskTypeFieldOption) TableName() string {
	return "task_type_field_options"
}

// BeforeCreate назначает UUID.
func (o *TaskTypeFieldOption) BeforeCreate(*gorm.DB) error {
	if o.ID == uuid.Nil {
		o.ID = uuid.New()
	}
	return nil
}

// TaskTypeEquipment — требование к оборудованию в типе задачи.
type TaskTypeEquipment struct {
	ID              uuid.UUID      `gorm:"type:uuid;primaryKey" json:"id"`
	TaskTypeID      uuid.UUID      `gorm:"type:uuid;not null;index" json:"task_type_id"`
	EquipmentTypeID uint64         `gorm:"not null;index" json:"equipment_type_id"`
	EquipmentType   *EquipmentType `gorm:"foreignKey:EquipmentTypeID" json:"equipment_type,omitempty"`
	MinQuantity     int            `gorm:"not null;default:1" json:"min_quantity"`
	MaxQuantity     int            `gorm:"not null;default:1" json:"max_quantity"`
	SortOrder       int            `gorm:"not null;default:0" json:"sort_order"`
}

// TableName фиксирует имя таблицы.
func (TaskTypeEquipment) TableName() string {
	return "task_type_equipment"
}

// TaskTypeServiceGroup — группа взаимоисключающих услуг.
type TaskTypeServiceGroup struct {
	ID         uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	TaskTypeID uuid.UUID `gorm:"type:uuid;not null;index" json:"task_type_id"`
	Code       string    `gorm:"type:text;not null" json:"code"`
	Name       string    `gorm:"type:text;not null" json:"name"`
	MinSelect  int       `gorm:"not null;default:1" json:"min_select"`
	MaxSelect  int       `gorm:"not null;default:1" json:"max_select"`
	SortOrder  int       `gorm:"not null;default:0" json:"sort_order"`
}

// TableName фиксирует имя таблицы.
func (TaskTypeServiceGroup) TableName() string {
	return "task_type_service_groups"
}

// TaskTypeService — услуга в шаблоне типа задачи.
type TaskTypeService struct {
	ID         uuid.UUID  `gorm:"type:uuid;primaryKey" json:"id"`
	TaskTypeID uuid.UUID  `gorm:"type:uuid;not null;index" json:"task_type_id"`
	GroupID    *uuid.UUID `gorm:"type:uuid;index" json:"group_id,omitempty"`
	GroupCode  string     `gorm:"-" json:"group_code,omitempty"`
	ServiceID  uuid.UUID  `gorm:"type:uuid;not null;index" json:"service_id"`
	Service    *Service   `gorm:"foreignKey:ServiceID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;" json:"service,omitempty"`
	Quantity   int        `gorm:"not null;default:1" json:"quantity"`
	IsDefault  bool       `gorm:"not null;default:false" json:"is_default"`
	SortOrder  int        `gorm:"not null;default:0" json:"sort_order"`
}

// TableName фиксирует имя таблицы.
func (TaskTypeService) TableName() string {
	return "task_type_services"
}

// TaskTypeProduct — требование к группе товаров в типе задачи.
type TaskTypeProduct struct {
	ID            uuid.UUID    `gorm:"type:uuid;primaryKey" json:"id"`
	TaskTypeID    uuid.UUID    `gorm:"type:uuid;not null;index" json:"task_type_id"`
	ProductTypeID uint64       `gorm:"not null;index" json:"product_type_id"`
	ProductType   *ProductType `gorm:"foreignKey:ProductTypeID" json:"product_type,omitempty"`
	ProductID     *uuid.UUID   `gorm:"type:uuid;index" json:"product_id,omitempty"`
	Product       *Product     `gorm:"foreignKey:ProductID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"product,omitempty"`
	Quantity      int          `gorm:"not null;default:1" json:"quantity"`
	Required      bool         `gorm:"not null;default:false" json:"required"`
	SortOrder     int          `gorm:"not null;default:0" json:"sort_order"`
}

// TableName фиксирует имя таблицы.
func (TaskTypeProduct) TableName() string {
	return "task_type_products"
}

// TaskServiceHistory — история замены услуги в задаче (для менеджера).
type TaskServiceHistory struct {
	ID             uuid.UUID  `gorm:"type:uuid;primaryKey" json:"id"`
	TaskID         uuid.UUID  `gorm:"type:uuid;not null;index" json:"task_id"`
	OldServiceID   *uuid.UUID `gorm:"type:uuid" json:"old_service_id,omitempty"`
	OldServiceName string     `gorm:"type:text;not null;default:''" json:"old_service_name"`
	OldUnitPrice   float64    `gorm:"type:numeric(12,2);not null;default:0" json:"old_unit_price"`
	NewServiceID   *uuid.UUID `gorm:"type:uuid" json:"new_service_id,omitempty"`
	NewServiceName string     `gorm:"type:text;not null;default:''" json:"new_service_name"`
	NewUnitPrice   float64    `gorm:"type:numeric(12,2);not null;default:0" json:"new_unit_price"`
	ChangedBy      *uuid.UUID `gorm:"type:uuid" json:"changed_by,omitempty"`
	ChangedByName  string     `gorm:"type:text;not null;default:''" json:"changed_by_name"`
	ChangedAt      time.Time  `gorm:"not null;default:now()" json:"changed_at"`
	Reason         string     `gorm:"type:text;not null;default:''" json:"reason"`
}

// TableName фиксирует имя таблицы.
func (TaskServiceHistory) TableName() string {
	return "task_service_history"
}
