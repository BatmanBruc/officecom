package domain

import (
	"time"

	"github.com/google/uuid"
)

// TaskStatusHistory — история смены статуса задачи.
type TaskStatusHistory struct {
	ID                uuid.UUID  `gorm:"type:uuid;primaryKey" json:"id"`
	TaskID            uuid.UUID  `gorm:"type:uuid;not null;index" json:"task_id"`
	OldStatus         TaskStatus `gorm:"type:text;not null;default:''" json:"old_status"`
	NewStatus         TaskStatus `gorm:"type:text;not null;default:''" json:"new_status"`
	OldPostponeReason string     `gorm:"type:text;not null;default:''" json:"old_postpone_reason"`
	NewPostponeReason string     `gorm:"type:text;not null;default:''" json:"new_postpone_reason"`
	Reason            string     `gorm:"type:text;not null;default:''" json:"reason"`
	ChangedBy         *uuid.UUID `gorm:"type:uuid" json:"changed_by,omitempty"`
	ChangedByName     string     `gorm:"type:text;not null;default:''" json:"changed_by_name"`
	ChangedAt         time.Time  `gorm:"not null;default:now()" json:"changed_at"`
}

// TableName фиксирует имя таблицы.
func (TaskStatusHistory) TableName() string {
	return "task_status_history"
}
