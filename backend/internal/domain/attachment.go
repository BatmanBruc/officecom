package domain

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type AttachmentOwnerType string

const (
	AttachmentOwnerOrder AttachmentOwnerType = "order"
	AttachmentOwnerTask  AttachmentOwnerType = "task"
)

// Attachment — файл, прикреплённый к заказу или задаче.
type Attachment struct {
	ID             uuid.UUID  `gorm:"type:uuid;primaryKey" json:"id"`
	OrderID        *uuid.UUID `gorm:"type:uuid;index" json:"order_id,omitempty"`
	TaskID         *uuid.UUID `gorm:"type:uuid;index" json:"task_id,omitempty"`
	FileName       string     `gorm:"type:text;not null" json:"file_name"`
	ContentType    string     `gorm:"type:text;not null" json:"content_type"`
	Size           int64      `gorm:"not null" json:"size"`
	StoragePath    string     `gorm:"type:text;not null;default:''" json:"-"`
	Data           []byte     `gorm:"type:bytea" json:"-"`
	URL            string     `gorm:"-" json:"url,omitempty"`
	UploadedByID   *uuid.UUID `gorm:"type:uuid;index" json:"uploaded_by_id,omitempty"`
	UploadedByName string     `gorm:"type:text;not null;default:''" json:"uploaded_by_name"`
	CreatedAt      time.Time  `json:"created_at"`
}

// TableName фиксирует имя таблицы.
func (Attachment) TableName() string {
	return "attachments"
}

// BeforeCreate назначает UUID.
func (a *Attachment) BeforeCreate(*gorm.DB) error {
	if a.ID == uuid.Nil {
		a.ID = uuid.New()
	}
	return nil
}
