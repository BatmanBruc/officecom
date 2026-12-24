package domain

import "time"

// CashRegisterModel — модель ККТ из реестра ФНС.
type CashRegisterModel struct {
	ID              uint64     `gorm:"primaryKey" json:"id"`
	Name            string     `gorm:"type:text;not null;uniqueIndex" json:"name"`
	Manufacturer    string     `gorm:"type:text;not null;default:''" json:"manufacturer"`
	ManufacturerINN string     `gorm:"column:manufacturer_inn;type:text;not null;default:''" json:"manufacturer_inn"`
	Version         string     `gorm:"type:text;not null;default:''" json:"version"`
	IsActive        bool       `gorm:"not null;default:true" json:"is_active"`
	ExcludedAt      *time.Time `gorm:"type:date" json:"excluded_at"`
	ExcludedReason  string     `gorm:"type:text;not null;default:''" json:"excluded_reason"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

// TableName фиксирует имя таблицы.
func (CashRegisterModel) TableName() string {
	return "cash_register_models"
}
