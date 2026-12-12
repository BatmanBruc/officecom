package domain

import "time"

// ProductType — группа товаров: чипы, тонеры, барабаны и т.п.
type ProductType struct {
	ID        uint64    `gorm:"primaryKey" json:"id"`
	Code      string    `gorm:"type:text;not null;uniqueIndex" json:"code"`
	Name      string    `gorm:"type:text;not null" json:"name"`
	CreatedAt time.Time `json:"created_at"`
}
