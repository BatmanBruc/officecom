package domain

import "time"

// DictionaryKind — вид справочника (например, «Модель касс»).
type DictionaryKind struct {
	ID          uint64    `gorm:"primaryKey" json:"id"`
	Slug        string    `gorm:"type:text;not null;uniqueIndex" json:"slug"`
	Name        string    `gorm:"type:text;not null" json:"name"`
	Description string    `gorm:"type:text;not null;default:''" json:"description"`
	IsActive    bool      `gorm:"not null;default:true" json:"is_active"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// DictionaryItem — значение справочника. ParentID позволяет строить
// зависимости между значениями, в том числе между разными видами.
type DictionaryItem struct {
	ID        uint64    `gorm:"primaryKey" json:"id"`
	KindID    uint64    `gorm:"not null;index" json:"kind_id"`
	ParentID  *uint64   `gorm:"index" json:"parent_id,omitempty"`
	Value     string    `gorm:"type:text;not null" json:"value"`
	Label     string    `gorm:"type:text;not null" json:"label"`
	SortOrder int       `gorm:"not null;default:0" json:"sort_order"`
	IsActive  bool      `gorm:"not null;default:true" json:"is_active"`
	Meta      JSONB     `gorm:"type:jsonb;not null;default:'{}'" json:"meta"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
