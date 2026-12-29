package domain

import (
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// User — клиент, инженер, менеджер или администратор компании.
//
// Сотрудники (engineer, manager, admin) создаются администратором или
// менеджером; клиенты регистрируются самостоятельно. Пароль хранится только в
// виде bcrypt-хеша.
type User struct {
	ID               uuid.UUID  `gorm:"type:uuid;primaryKey" json:"id"`
	Role             Role       `gorm:"type:varchar(20);not null;index;check:role IN ('client','engineer','manager','admin')" json:"role"`
	ClientType       ClientType `gorm:"type:varchar(20);not null;default:'individual'" json:"client_type"`
	OrganizationName string     `gorm:"size:255;not null;default:''" json:"organization_name"`
	INN              string     `gorm:"size:12;not null;default:''" json:"inn"`
	LastName         string     `gorm:"size:100;not null;default:''" json:"last_name"`
	FirstName        string     `gorm:"size:100;not null;default:''" json:"first_name"`
	MiddleName       string     `gorm:"size:100;not null;default:''" json:"middle_name"`
	Email            string     `gorm:"size:255;not null;uniqueIndex" json:"email"`
	Phone            string     `gorm:"size:32" json:"phone"`
	PasswordHash     string     `gorm:"size:255;not null" json:"-"`
	IsActive         bool       `gorm:"not null;default:true" json:"is_active"`
	Sections         []string   `gorm:"type:jsonb;not null;default:'[]';serializer:json" json:"sections"`

	// Competencies — типы задач, которые инженер умеет выполнять.
	Competencies []TaskType `gorm:"many2many:engineer_task_type_competencies;" json:"competencies,omitempty"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ClientType — вид клиента: физическое лицо или организация.
type ClientType string

const (
	ClientTypeIndividual   ClientType = "individual"
	ClientTypeOrganization ClientType = "organization"
)

// Valid сообщает, поддерживается ли вид клиента.
func (t ClientType) Valid() bool {
	return t == ClientTypeIndividual || t == ClientTypeOrganization
}

// DisplayName возвращает ФИО для интерфейса и истории заказа.
func (u User) DisplayName() string {
	if u.ClientType == ClientTypeOrganization {
		if name := strings.TrimSpace(u.OrganizationName); name != "" {
			return name
		}
	}
	parts := make([]string, 0, 3)
	for _, part := range []string{u.LastName, u.FirstName, u.MiddleName} {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			parts = append(parts, trimmed)
		}
	}
	return strings.Join(parts, " ")
}

// BeforeCreate назначает UUID, если он не задан явно.
func (u *User) BeforeCreate(*gorm.DB) error {
	if u.ID == uuid.Nil {
		u.ID = uuid.New()
	}
	return nil
}
