package repository

import (
	"context"
	"time"

	"github.com/google/uuid"

	"officecom/backend/internal/domain"
)

// Page — параметры пагинации.
type Page struct {
	Limit  int
	Offset int
}

// UserFilter — фильтр списка пользователей.
type UserFilter struct {
	Role                *domain.Role
	ServiceID           *uuid.UUID
	IsActive            *bool
	ExcludeAdmins       bool
	Search              string
	PreloadCompetencies bool
	Page                Page
}

// ServiceFilter — фильтр списка услуг.
type ServiceFilter struct {
	ActiveOnly bool
	IsActive   *bool
	Search     string
	Page       Page
}

// OrderFilter — фильтр списка заказов.
type OrderFilter struct {
	Status     *domain.OrderStatus
	ClientID   *uuid.UUID
	EngineerID *uuid.UUID
	ServiceID  *uuid.UUID
	IsAsap     *bool
	Page       Page
}

// NotificationFilter — фильтр уведомлений пользователя.
type NotificationFilter struct {
	UnreadOnly bool
	OrderID    *uuid.UUID
	Page       Page
}

// UserRepository — доступ к пользователям.
type UserRepository interface {
	Create(ctx context.Context, user *domain.User) error
	Update(ctx context.Context, user *domain.User) error
	FindByID(ctx context.Context, id uuid.UUID) (*domain.User, error)
	FindByEmail(ctx context.Context, email string) (*domain.User, error)
	List(ctx context.Context, filter UserFilter) ([]domain.User, int64, error)
}

// CompetencyRepository — доступ к join-таблице компетенций инженеров.
type CompetencyRepository interface {
	Replace(ctx context.Context, userID uuid.UUID, serviceIDs []uuid.UUID) error
	ListServiceIDs(ctx context.Context, userID uuid.UUID) ([]uuid.UUID, error)
}

// ServiceRepository — доступ к каталогу услуг.
type ServiceRepository interface {
	Create(ctx context.Context, service *domain.Service) error
	Update(ctx context.Context, service *domain.Service) error
	FindByID(ctx context.Context, id uuid.UUID) (*domain.Service, error)
	FindBySlug(ctx context.Context, slug string) (*domain.Service, error)
	List(ctx context.Context, filter ServiceFilter) ([]domain.Service, int64, error)
}

// OrderRepository — доступ к заказам-корзинам.
type OrderRepository interface {
	Create(ctx context.Context, order *domain.Order) error
	Update(ctx context.Context, order *domain.Order) error
	UpdateItem(ctx context.Context, item *domain.OrderItem) error
	UpdateWithItems(ctx context.Context, order *domain.Order) error
	UpdateWithHistory(ctx context.Context, order *domain.Order, history *domain.OrderStatusHistory) error
	FindByID(ctx context.Context, id uuid.UUID) (*domain.Order, error)
	FindByPublicToken(ctx context.Context, token string) (*domain.Order, error)
	List(ctx context.Context, filter OrderFilter) ([]domain.Order, int64, error)
	AddStatusHistory(ctx context.Context, history *domain.OrderStatusHistory) error
}

// OrderItemRepository — доступ к позициям заказов.
type OrderItemRepository interface {
	Create(ctx context.Context, item *domain.OrderItem) error
	Update(ctx context.Context, item *domain.OrderItem) error
	FindByID(ctx context.Context, id uuid.UUID) (*domain.OrderItem, error)
	ListByOrderID(ctx context.Context, orderID uuid.UUID) ([]domain.OrderItem, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

// OrderStatusHistoryRepository — доступ к истории статусов заказов.
type OrderStatusHistoryRepository interface {
	Create(ctx context.Context, history *domain.OrderStatusHistory) error
	ListByOrderID(ctx context.Context, orderID uuid.UUID) ([]domain.OrderStatusHistory, error)
}

// NotificationRepository — доступ к уведомлениям.
type NotificationRepository interface {
	Create(ctx context.Context, notification *domain.Notification) error
	FindByID(ctx context.Context, id uuid.UUID) (*domain.Notification, error)
	ListByUser(ctx context.Context, userID uuid.UUID, filter NotificationFilter) ([]domain.Notification, int64, error)
	CountUnread(ctx context.Context, userID uuid.UUID) (int64, error)
	MarkRead(ctx context.Context, userID, notificationID uuid.UUID) (*domain.Notification, error)
	MarkAllRead(ctx context.Context, userID uuid.UUID) (int64, error)
}

// RefreshTokenRepository — доступ к серверным сессиям.
type RefreshTokenRepository interface {
	Create(ctx context.Context, token *domain.RefreshToken) error
	FindActiveByHash(ctx context.Context, tokenHash string) (*domain.RefreshToken, error)
	Revoke(ctx context.Context, id uuid.UUID, at time.Time) error
	RevokeAllForUser(ctx context.Context, userID uuid.UUID, at time.Time) (int64, error)
	DeleteExpired(ctx context.Context, before time.Time) (int64, error)
}

// PasswordResetTokenRepository — доступ к одноразовым токенам сброса пароля.
type PasswordResetTokenRepository interface {
	Create(ctx context.Context, token *domain.PasswordResetToken) error
	FindActiveByHash(ctx context.Context, tokenHash string) (*domain.PasswordResetToken, error)
	MarkUsed(ctx context.Context, id uuid.UUID, at time.Time) error
	InvalidateForUser(ctx context.Context, userID uuid.UUID, at time.Time) (int64, error)
	DeleteExpired(ctx context.Context, before time.Time) (int64, error)
}
