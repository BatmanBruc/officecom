package domain

import (
	"crypto/rand"
	"encoding/base64"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Order — заказ-корзина, содержащий одну или несколько услуг.
//
// Позиции заказа (OrderItem) хранят снимок названия услуги, выбранных опций и
// цены: изменение каталога не должно менять уже созданные заказы.
type Order struct {
	ID uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`

	// ExternalID — технический номер записи из внешней системы.
	ExternalID string `gorm:"size:64;index" json:"external_id,omitempty"`
	// Number — человекочитаемый номер заказа.
	Number string `gorm:"size:32;index" json:"number,omitempty"`
	// Master — мастер, назначенный во внешней системе.
	Master string `gorm:"size:200" json:"master"`
	// ExternalStatusCode — исходный числовой статус из внешней системы.
	// Рабочий статус заказа хранится в Status.
	ExternalStatusCode int `gorm:"not null;default:0" json:"external_status_code,omitempty"`

	// PublicToken — секрет публичной ссылки для гостевого просмотра.
	PublicToken string `gorm:"size:64;not null;uniqueIndex" json:"public_token"`

	ClientID *uuid.UUID `gorm:"type:uuid;index" json:"client_id,omitempty"`
	Client   *User      `gorm:"foreignKey:ClientID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;" json:"client,omitempty"`

	ManagerID *uuid.UUID `gorm:"type:uuid;index" json:"manager_id,omitempty"`
	Manager   *User      `gorm:"foreignKey:ManagerID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;" json:"manager,omitempty"`

	EngineerID *uuid.UUID `gorm:"type:uuid;index" json:"engineer_id,omitempty"`
	Engineer   *User      `gorm:"foreignKey:EngineerID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;" json:"engineer,omitempty"`

	// Items — позиции корзины.
	Items []OrderItem `gorm:"foreignKey:OrderID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"items"`

	// Tasks — рабочие задачи по заказу.
	Tasks []Task `gorm:"foreignKey:OrderID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"tasks,omitempty"`

	// Equipment — оборудование, которое клиент передал для выполнения заказа.
	Equipment []OrderEquipment `gorm:"foreignKey:OrderID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"equipment"`

	// Products — товары, добавленные в заказ отдельно от задач.
	Products []OrderProduct `gorm:"foreignKey:OrderID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"products"`
	// PurchasedEquipment — созданное/привязанное оборудование при подтверждении оплаты.
	PurchasedEquipment []ClientEquipment `gorm:"-" json:"purchased_equipment,omitempty"`
	// Returns — отдельные возвраты по заказу (задач и товаров).
	Returns []OrderReturn `gorm:"foreignKey:OrderID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"returns,omitempty"`
	// Payments — платежи и возвраты части суммы по заказу.
	Payments []OrderPaymentOperation `gorm:"foreignKey:OrderID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"payments,omitempty"`
	// ExtraCharges — дополнительные суммы, добавляемые к итогу заказа.
	ExtraCharges []OrderExtraCharge `gorm:"foreignKey:OrderID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"extra_charges,omitempty"`

	FulfillmentType FulfillmentType `gorm:"type:varchar(20);not null;check:fulfillment_type IN ('pickup','remote','delivery')" json:"fulfillment_type"`
	Address         string          `gorm:"size:500" json:"address"`

	ContactName   string     `gorm:"size:200;not null" json:"contact_name"`
	ContactPhone  string     `gorm:"size:32;not null" json:"contact_phone"`
	Comment       string     `gorm:"type:text" json:"comment"`
	IsAsap        bool       `gorm:"not null;default:false" json:"is_asap"`
	WorkStartDate *time.Time `json:"work_start_date,omitempty"`
	DueDate       *time.Time `json:"due_date,omitempty"`

	Status OrderStatus `gorm:"type:varchar(20);not null;default:'new';index;check:status IN ('new','formed','ready','completed')" json:"status"`
	// StatusCode — числовой код статуса для API и фронтенда.
	StatusCode int `gorm:"-" json:"status_code"`

	PaymentMethod PaymentMethod `gorm:"type:varchar(20);not null;default:'cash';check:payment_method = 'cash'" json:"payment_method"`
	PaymentStatus PaymentStatus `gorm:"type:varchar(20);not null;default:'unpaid';check:payment_status IN ('unpaid','partially_paid','paid','partial_refunded','refunded')" json:"payment_status"`

	// TotalPrice — сумма всех позиций в рублях.
	TotalPrice     float64    `gorm:"type:numeric(12,2);not null;default:0" json:"total_price"`
	PaidAmount     float64    `gorm:"column:paid_amount;type:numeric(12,2);not null;default:0" json:"paid_amount"`
	RefundedAmount float64    `gorm:"column:refunded_amount;type:numeric(12,2);not null;default:0" json:"refunded_amount"`
	Currency       string     `gorm:"size:3;not null;default:'RUB'" json:"currency"`
	PaidAt         *time.Time `json:"paid_at,omitempty"`

	StatusHistory []OrderStatusHistory `gorm:"foreignKey:OrderID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"status_history,omitempty"`

	CreatedAt time.Time `gorm:"index" json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// BeforeCreate назначает UUID и публичный токен.
func (o *Order) BeforeCreate(*gorm.DB) error {
	if o.ID == uuid.Nil {
		o.ID = uuid.New()
	}
	if o.PublicToken == "" {
		token, err := NewPublicToken()
		if err != nil {
			return err
		}
		o.PublicToken = token
	}
	return nil
}

// AfterFind заполняет числовой код статуса.
func (o *Order) AfterFind(*gorm.DB) error {
	o.StatusCode = o.Status.Code()
	if o.Items == nil {
		o.Items = []OrderItem{}
	}
	if o.Tasks == nil {
		o.Tasks = []Task{}
	}
	if o.Equipment == nil {
		o.Equipment = []OrderEquipment{}
	}
	if o.Products == nil {
		o.Products = []OrderProduct{}
	}
	return nil
}

// OrderProduct вЂ” С‚РѕРІР°СЂ, РґРѕР±Р°РІР»РµРЅРЅС‹Р№ РІ Р·Р°РєР°Р· РЅР°РїСЂСЏРјСѓСЋ.
type OrderProduct struct {
	ID      uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	OrderID uuid.UUID `gorm:"type:uuid;not null;index" json:"-"`

	ProductID *uuid.UUID `gorm:"index" json:"product_id,omitempty"`
	Product   *Product   `gorm:"constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;" json:"product,omitempty"`

	ProductName string  `gorm:"type:text;not null;default:''" json:"product_name"`
	Quantity    int     `gorm:"not null;default:1" json:"quantity"`
	Unit        string  `gorm:"size:30;not null;default:'шт'" json:"unit"`
	UnitPrice   float64 `gorm:"type:numeric(12,2);not null;default:0" json:"unit_price"`
	TotalPrice  float64 `gorm:"type:numeric(12,2);not null;default:0" json:"total_price"`

	EquipmentID       *uint64    `gorm:"index" json:"equipment_id,omitempty"`
	Equipment         *Equipment `gorm:"foreignKey:EquipmentID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;" json:"equipment,omitempty"`
	EquipmentIssuedAt *time.Time `json:"equipment_issued_at,omitempty"`

	CreatedBy *uuid.UUID `gorm:"type:uuid" json:"created_by,omitempty"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

// BeforeCreate РЅР°Р·РЅР°С‡Р°РµС‚ UUID, РµСЃР»Рё РѕРЅ РЅРµ Р·Р°РґР°РЅ СЏРІРЅРѕ.
func (p *OrderProduct) BeforeCreate(*gorm.DB) error {
	if p.ID == uuid.Nil {
		p.ID = uuid.New()
	}
	return nil
}

// OrderEquipment — оборудование клиента, принятое по заказу.
type OrderEquipment struct {
	ID      uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	OrderID uuid.UUID `gorm:"type:uuid;not null;index" json:"-"`

	Name         string         `gorm:"size:200;not null" json:"name"`
	Model        string         `gorm:"size:200" json:"model"`
	Barcode      string         `gorm:"size:200;not null" json:"barcode"`
	SerialNumber string         `gorm:"size:200" json:"serial_number"`
	Comment      string         `gorm:"size:500" json:"comment"`
	TypeID       *uint64        `gorm:"column:type_id" json:"type_id"`
	Type         *EquipmentType `gorm:"foreignKey:TypeID" json:"type,omitempty"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// BeforeCreate назначает UUID, если он не задан явно.
func (e *OrderEquipment) BeforeCreate(*gorm.DB) error {
	if e.ID == uuid.Nil {
		e.ID = uuid.New()
	}
	return nil
}

// OrderItem — одна услуга в заказе-корзине.
type OrderItem struct {
	ID      uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	OrderID uuid.UUID `gorm:"type:uuid;not null;index" json:"order_id"`

	ServiceID uuid.UUID `gorm:"type:uuid;not null;index" json:"service_id"`
	Service   *Service  `gorm:"constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;" json:"service,omitempty"`

	// Снимок каталожных данных на момент оформления.
	ServiceName     string `gorm:"size:200;not null" json:"service_name"`
	TechnicalDocURL string `gorm:"size:500" json:"technical_doc_url"`

	// Options — выбранные опции услуги (снимок, JSONB).
	Options SelectedOptions `gorm:"type:jsonb;not null;default:'[]'" json:"options"`

	Quantity int `gorm:"not null;default:1;check:quantity > 0" json:"quantity"`

	// Comment — комментарий клиента к услуге.
	Comment string `gorm:"type:text" json:"comment"`

	// UnitPrice — цена за единицу с учётом опций, TotalPrice — за всю позицию.
	UnitPrice  float64 `gorm:"type:numeric(12,2);not null;default:0" json:"unit_price"`
	TotalPrice float64 `gorm:"type:numeric(12,2);not null;default:0" json:"total_price"`

	// InitialUnitPrice — цена на момент оформления заказа.
	InitialUnitPrice float64 `gorm:"type:numeric(12,2);not null;default:0" json:"initial_unit_price"`
	// PriceAdjustmentComment — причина повышения цены инженером.
	PriceAdjustmentComment string     `gorm:"type:text" json:"price_adjustment_comment"`
	PriceAdjustedAt        *time.Time `json:"price_adjusted_at,omitempty"`

	// WorkDone и CompletedAt заполняются, когда услуга по позиции выполнена.
	WorkDone    string     `gorm:"type:text" json:"work_done"`
	CompletedAt *time.Time `json:"completed_at"`

	Position int `gorm:"not null;default:0" json:"position"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// BeforeCreate назначает UUID, если он не задан явно.
func (i *OrderItem) BeforeCreate(*gorm.DB) error {
	if i.ID == uuid.Nil {
		i.ID = uuid.New()
	}
	return nil
}

// RecalculateTotal пересчитывает стоимость позиции.
func (i *OrderItem) RecalculateTotal() {
	i.TotalPrice = i.UnitPrice * float64(i.Quantity)
}

// RecalculateTotal пересчитывает стоимость всех позиций и заказа.
func (o *Order) RecalculateTotal() {
	var total float64
	for index := range o.Items {
		o.Items[index].RecalculateTotal()
		total += o.Items[index].TotalPrice
	}
	o.TotalPrice = total
}

// NewPublicToken возвращает криптостойкий токен публичной ссылки (32 байта).
func NewPublicToken() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

// OrderStatusHistory — запись таймлайна заказа.
type OrderStatusHistory struct {
	ID      uint        `gorm:"primaryKey" json:"id"`
	OrderID uuid.UUID   `gorm:"type:uuid;not null;index" json:"order_id"`
	Status  OrderStatus `gorm:"type:varchar(20);not null" json:"status"`
	// StatusCode — числовой код статуса для API и фронтенда.
	StatusCode int `gorm:"-" json:"status_code"`
	// EventType заполняется для событий журнала (добавление позиции, оплата и т.п.).
	EventType string `gorm:"type:varchar(40);not null;default:''" json:"event_type,omitempty"`
	Comment   string `gorm:"type:text" json:"comment"`

	ChangedByID *uuid.UUID `gorm:"type:uuid;index" json:"changed_by_id,omitempty"`
	ChangedBy   *User      `gorm:"foreignKey:ChangedByID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;" json:"changed_by,omitempty"`

	CreatedAt time.Time `json:"created_at"`
}

// AfterFind заполняет числовой код статуса.
func (h *OrderStatusHistory) AfterFind(*gorm.DB) error {
	h.StatusCode = h.Status.Code()
	return nil
}
