package domain

import (
	"time"

	"github.com/google/uuid"
)

// TaskEvent — событие процесса выполнения задачи (таймеры, комплектующие и т.п.).
type TaskEvent struct {
	ID            uint64     `gorm:"primaryKey" json:"id"`
	TaskID        uuid.UUID  `gorm:"type:uuid;not null;index" json:"task_id"`
	EventType     string     `gorm:"type:text;not null;default:''" json:"event_type"`
	Message       string     `gorm:"type:text;not null;default:''" json:"message"`
	CreatedByID   *uuid.UUID `gorm:"type:uuid" json:"created_by_id,omitempty"`
	CreatedByName string     `gorm:"type:text;not null;default:''" json:"created_by_name"`
	CreatedAt     time.Time  `json:"created_at"`
}

// TableName фиксирует имя таблицы.
func (TaskEvent) TableName() string {
	return "task_events"
}
