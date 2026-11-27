package repository

import "gorm.io/gorm"

// Repositories — агрегат всех репозиториев приложения.
type Repositories struct {
	Users               UserRepository
	Competencies        CompetencyRepository
	Services            ServiceRepository
	Orders              OrderRepository
	OrderItems          OrderItemRepository
	OrderStatusHistory  OrderStatusHistoryRepository
	Notifications       NotificationRepository
	RefreshTokens       RefreshTokenRepository
	PasswordResetTokens PasswordResetTokenRepository
}

// New создаёт набор GORM-репозиториев.
func New(db *gorm.DB) *Repositories {
	return &Repositories{
		Users:               newUserRepository(db),
		Competencies:        newCompetencyRepository(db),
		Services:            newServiceRepository(db),
		Orders:              newOrderRepository(db),
		OrderItems:          newOrderItemRepository(db),
		OrderStatusHistory:  newOrderStatusHistoryRepository(db),
		Notifications:       newNotificationRepository(db),
		RefreshTokens:       newRefreshTokenRepository(db),
		PasswordResetTokens: newPasswordResetTokenRepository(db),
	}
}
