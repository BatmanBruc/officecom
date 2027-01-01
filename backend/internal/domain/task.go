package domain

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// TaskStatus — статус рабочей задачи.
type TaskStatus string

const (
	TaskStatusCreated    TaskStatus = "created"     // Создан
	TaskStatusPostponed  TaskStatus = "postponed"   // Отложен
	TaskStatusReturned   TaskStatus = "returned"    // Возвращен
	TaskStatusInProgress TaskStatus = "in_progress" // В работе
	TaskStatusDone       TaskStatus = "done"        // Выполнено
	TaskStatusRefused    TaskStatus = "refused"     // Отказ
)

// Valid проверяет допустимость статуса задачи.
func (s TaskStatus) Valid() bool {
	switch s {
	case TaskStatusCreated, TaskStatusPostponed, TaskStatusReturned,
		TaskStatusInProgress, TaskStatusDone, TaskStatusRefused:
		return true
	default:
		return false
	}
}

// Label возвращает человекочитаемое название статуса задачи.
func (s TaskStatus) Label() string {
	switch s {
	case TaskStatusCreated:
		return "Создан"
	case TaskStatusPostponed:
		return "Отложен"
	case TaskStatusReturned:
		return "Возвращен"
	case TaskStatusInProgress:
		return "В работе"
	case TaskStatusDone:
		return "Выполнено"
	case TaskStatusRefused:
		return "Отказ"
	default:
		return ""
	}
}

// CanTransitionTo проверяет допустимость перехода между статусами задачи.
func (s TaskStatus) CanTransitionTo(next TaskStatus) bool {
	switch s {
	case TaskStatusCreated:
		return next == TaskStatusPostponed || next == TaskStatusInProgress
	case TaskStatusPostponed:
		return next == TaskStatusInProgress
	case TaskStatusInProgress:
		return next == TaskStatusPostponed || next == TaskStatusDone
	case TaskStatusDone:
		return next == TaskStatusReturned
	case TaskStatusReturned:
		return next == TaskStatusInProgress
	default:
		return false
	}
}

// Task — рабочий наряд по заказу. Задача ссылается на оборудование,
// услуги и товары, но сами справочники о задаче не знают.
type Task struct {
	ID      uuid.UUID  `gorm:"type:uuid;primaryKey" json:"id"`
	OrderID *uuid.UUID `gorm:"type:uuid;index" json:"order_id,omitempty"`
	Order   *Order     `gorm:"foreignKey:OrderID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;" json:"-"`

	ExternalID         string `gorm:"column:external_id;type:text" json:"external_id,omitempty"`
	ExternalNumber     string `gorm:"column:external_number;type:text;not null;default:''" json:"external_number,omitempty"`
	ExternalStatusCode int    `gorm:"column:external_status_code;not null;default:0" json:"external_status_code,omitempty"`
	ClientName         string `gorm:"column:client_name;type:text;not null;default:''" json:"client_name,omitempty"`
	ClientPhone        string `gorm:"column:client_phone;type:text;not null;default:''" json:"client_phone,omitempty"`
	Master             string `gorm:"column:master;type:text;not null;default:''" json:"master,omitempty"`

	TaskTypeID   *uuid.UUID `gorm:"type:uuid;index" json:"task_type_id,omitempty"`
	TaskTypeName string     `gorm:"type:text;not null;default:''" json:"task_type_name"`
	TaskTypeCode string     `gorm:"->;column:task_type_code" json:"task_type_code,omitempty"`

	EngineerID *uuid.UUID `gorm:"type:uuid;index" json:"engineer_id,omitempty"`
	Engineer   *User      `gorm:"foreignKey:EngineerID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;" json:"engineer,omitempty"`

	Status TaskStatus `gorm:"type:text;not null;default:'created'" json:"status"`

	ClientComment     string     `gorm:"type:text;not null;default:''" json:"client_comment"`
	WorkDone          string     `gorm:"type:text;not null;default:''" json:"work_done"`
	PostponeReason    string     `gorm:"column:postpone_reason;type:text;not null;default:''" json:"postpone_reason"`
	DueDate           *time.Time `json:"due_date,omitempty"`
	CompletedAt       *time.Time `json:"completed_at,omitempty"`
	WorkStartedAt     *time.Time `json:"work_started_at,omitempty"`
	WorkStoppedAt     *time.Time `json:"work_stopped_at,omitempty"`
	WorkPausedSeconds int        `gorm:"not null;default:0" json:"work_paused_seconds,omitempty"`
	RefillStartedAt   *time.Time `json:"refill_started_at,omitempty"`
	RefillFinishedAt  *time.Time `json:"refill_finished_at,omitempty"`

	Attributes JSONB `gorm:"type:jsonb;not null;default:'{}'" json:"attributes"`

	Equipment []TaskEquipment   `gorm:"foreignKey:TaskID" json:"equipment"`
	Services  []TaskServiceItem `gorm:"foreignKey:TaskID" json:"services"`
	Products  []TaskProductItem `gorm:"foreignKey:TaskID" json:"products"`
	Returns   []OrderReturn     `gorm:"foreignKey:TaskID" json:"returns,omitempty"`

	// Read-only поля заказа для проверок на фронтенде (список задач).
	OrderStatus        OrderStatus   `gorm:"->;column:order_status" json:"order_status,omitempty"`
	OrderPaymentStatus PaymentStatus `gorm:"->;column:order_payment_status" json:"order_payment_status,omitempty"`
	OrderIsAsap        bool          `gorm:"->;column:order_is_asap" json:"order_is_asap,omitempty"`

	Position int `gorm:"not null;default:0" json:"position"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName фиксирует имя таблицы задач.
func (Task) TableName() string {
	return "tasks"
}

// BeforeCreate назначает UUID, если он не задан явно.
func (t *Task) BeforeCreate(*gorm.DB) error {
	if t.ID == uuid.Nil {
		t.ID = uuid.New()
	}
	return nil
}

// TaskEquipment — оборудование клиента, входящее в задачу.
type TaskEquipment struct {
	ID                uint64    `gorm:"primaryKey" json:"id"`
	TaskID            uuid.UUID `gorm:"type:uuid;not null;index" json:"task_id"`
	ClientEquipmentID *uint64   `gorm:"index" json:"client_equipment_id,omitempty"`
	EquipmentName     string    `gorm:"type:text;not null;default:''" json:"equipment_name"`
	EquipmentBarcode  string    `gorm:"type:text;not null;default:''" json:"equipment_barcode"`
}

// TableName фиксирует имя таблицы.
func (TaskEquipment) TableName() string {
	return "task_equipment"
}

// TaskServiceItem — услуга, входящая в задачу.
type TaskServiceItem struct {
	ID                uint64          `gorm:"primaryKey" json:"id"`
	TaskID            uuid.UUID       `gorm:"type:uuid;not null;index" json:"task_id"`
	ServiceID         uuid.UUID       `gorm:"type:uuid;not null;index" json:"service_id"`
	Service           *Service        `gorm:"foreignKey:ServiceID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;" json:"-"`
	TaskTypeServiceID *uuid.UUID      `gorm:"type:uuid" json:"task_type_service_id,omitempty"`
	ServiceGroupID    *uuid.UUID      `gorm:"type:uuid" json:"service_group_id,omitempty"`
	ServiceGroupCode  string          `gorm:"type:text;not null;default:''" json:"service_group_code"`
	ClientEquipmentID *uint64         `gorm:"index" json:"client_equipment_id,omitempty"`
	ServiceName       string          `gorm:"size:200;not null" json:"service_name"`
	Options           SelectedOptions `gorm:"type:jsonb;not null;default:'[]'" json:"options,omitempty"`

	Quantity   int     `gorm:"not null" json:"quantity"`
	UnitPrice  float64 `gorm:"type:numeric(12,2);not null;default:0" json:"unit_price,omitempty"`
	TotalPrice float64 `gorm:"type:numeric(12,2);not null;default:0" json:"total_price,omitempty"`

	InitialUnitPrice       float64    `gorm:"type:numeric(12,2);not null;default:0" json:"initial_unit_price,omitempty"`
	PriceAdjustmentComment string     `gorm:"type:text;not null;default:''" json:"price_adjustment_comment,omitempty"`
	PriceAdjustedAt        *time.Time `json:"price_adjusted_at,omitempty"`
}

// TableName фиксирует имя таблицы.
func (TaskServiceItem) TableName() string {
	return "task_services"
}

// RecalculateTotal пересчитывает стоимость строки услуги.
func (i *TaskServiceItem) RecalculateTotal() {
	i.TotalPrice = i.UnitPrice * float64(i.Quantity)
}

// TaskProductItem — товар, входящий в задачу.
type TaskProductItem struct {
	ID                uint64         `gorm:"primaryKey" json:"id"`
	TaskID            uuid.UUID      `gorm:"type:uuid;not null;index" json:"task_id"`
	ProductID         *uuid.UUID     `gorm:"type:uuid;index" json:"product_id,omitempty"`
	Product           *Product       `gorm:"foreignKey:ProductID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;" json:"-"`
	TaskTypeProductID *uuid.UUID     `gorm:"type:uuid" json:"task_type_product_id,omitempty"`
	ProductTypeID     *uint64        `gorm:"index" json:"product_type_id,omitempty"`
	ProductType       *EquipmentType `gorm:"foreignKey:ProductTypeID" json:"product_type,omitempty"`
	ProductName       string         `gorm:"size:200;not null" json:"product_name"`
	Unit              string         `gorm:"size:30;not null;default:'шт'" json:"unit"`

	Quantity   int     `gorm:"not null" json:"quantity"`
	UnitPrice  float64 `gorm:"type:numeric(12,2);not null;default:0" json:"unit_price,omitempty"`
	TotalPrice float64 `gorm:"type:numeric(12,2);not null;default:0" json:"total_price,omitempty"`
}

// TableName фиксирует имя таблицы.
func (TaskProductItem) TableName() string {
	return "task_products"
}

// RecalculateTotal пересчитывает стоимость строки товара.
func (i *TaskProductItem) RecalculateTotal() {
	i.TotalPrice = i.UnitPrice * float64(i.Quantity)
}
