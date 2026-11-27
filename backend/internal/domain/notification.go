package domain

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// NotificationChannel — канал доставки уведомления.
type NotificationChannel string

const (
	NotificationChannelInApp    NotificationChannel = "in_app"
	NotificationChannelEmail    NotificationChannel = "email"
	NotificationChannelSMS      NotificationChannel = "sms"
	NotificationChannelTelegram NotificationChannel = "telegram"
)

// Valid сообщает, поддерживается ли канал.
func (c NotificationChannel) Valid() bool {
	switch c {
	case NotificationChannelInApp, NotificationChannelEmail, NotificationChannelSMS, NotificationChannelTelegram:
		return true
	default:
		return false
	}
}

// NotificationStatus — состояние доставки уведомления.
type NotificationStatus string

const (
	NotificationStatusPending NotificationStatus = "pending"
	NotificationStatusSent    NotificationStatus = "sent"
	NotificationStatusFailed  NotificationStatus = "failed"
)

// Valid сообщает, поддерживается ли статус доставки.
func (s NotificationStatus) Valid() bool {
	switch s {
	case NotificationStatusPending, NotificationStatusSent, NotificationStatusFailed:
		return true
	default:
		return false
	}
}

// NotificationType — причина уведомления.
type NotificationType string

const (
	NotificationTypeOrderCreated       NotificationType = "order_created"
	NotificationTypeOrderAssigned      NotificationType = "order_assigned"
	NotificationTypeOrderStatusChanged NotificationType = "order_status_changed"
	NotificationTypePaymentPaid        NotificationType = "payment_paid"
)

// Notification — уведомление пользователю.
type Notification struct {
	ID      uuid.UUID  `gorm:"type:uuid;primaryKey" json:"id"`
	UserID  uuid.UUID  `gorm:"type:uuid;not null;index" json:"user_id"`
	User    *User      `gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"user,omitempty"`
	OrderID *uuid.UUID `gorm:"type:uuid;index" json:"order_id,omitempty"`
	Order   *Order     `gorm:"foreignKey:OrderID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;" json:"order,omitempty"`

	Type    NotificationType    `gorm:"type:varchar(40);not null;index" json:"type"`
	Channel NotificationChannel `gorm:"type:varchar(20);not null;default:'in_app';check:channel IN ('in_app','email','sms','telegram')" json:"channel"`
	Status  NotificationStatus  `gorm:"type:varchar(20);not null;default:'pending';index;check:status IN ('pending','sent','failed')" json:"status"`

	Title   string `gorm:"size:200;not null" json:"title"`
	Message string `gorm:"type:text;not null" json:"message"`
	Payload JSONB  `gorm:"type:jsonb;not null;default:'{}'" json:"payload"`

	ReadAt *time.Time `gorm:"index" json:"read_at,omitempty"`
	SentAt *time.Time `json:"sent_at,omitempty"`

	CreatedAt time.Time `gorm:"index" json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// BeforeCreate назначает UUID, если он не задан явно.
func (n *Notification) BeforeCreate(*gorm.DB) error {
	if n.ID == uuid.Nil {
		n.ID = uuid.New()
	}
	if n.Channel == "" {
		n.Channel = NotificationChannelInApp
	}
	if n.Status == "" {
		n.Status = NotificationStatusPending
	}
	return nil
}
