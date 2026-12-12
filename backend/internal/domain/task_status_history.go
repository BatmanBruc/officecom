package domain

import (
	"time"

	"github.com/google/uuid"
)

// TaskStatusHistory — история смены статуса задачи.
type TaskStatusHistory struct {
	ID               uuid.UUID  `gorm:"type:uuid;primaryKey" json:"id"`
	TaskID           uuid.UUID  `gorm:"type:uuid;not null;index" json:"task_id"`
	OldStatus        TaskStatus `gorm:"type:text;not null;default:''" json:"old_status"`
	NewStatus        TaskStatus `gorm:"type:text;not null;default:''" json:"new_status"`
	OldWaitingReason string     `gorm:"type:text;not null;default:''" json:"old_waiting_reason"`
	NewWaitingReason string     `gorm:"type:text;not null;default:''" json:"new_waiting_reason"`
	ChangedBy        *uuid.UUID `gorm:"type:uuid" json:"changed_by,omitempty"`
	ChangedByName    string     `gorm:"type:text;not null;default:''" json:"changed_by_name"`
	ChangedAt        time.Time  `gorm:"not null;default:now()" json:"changed_at"`
}

// TableName фиксирует имя таблицы.
func (TaskStatusHistory) TableName() string {
	return "task_status_history"
}
