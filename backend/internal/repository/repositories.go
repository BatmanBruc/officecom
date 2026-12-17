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
	Returns             ReturnRepository
	Notifications       NotificationRepository
	RefreshTokens       RefreshTokenRepository
	PasswordResetTokens PasswordResetTokenRepository
	Products            ProductRepository
	Actions             ActionRepository
	EquipmentTypes      EquipmentTypeRepository
	Equipment           EquipmentRepository
	ClientEquipment     ClientEquipmentRepository
	Tasks               TaskRepository
	TaskEvents          TaskEventRepository
	TaskTypes           TaskTypeRepository
	ProductTypes        ProductTypeRepository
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
		Returns:             newReturnRepository(db),
		Notifications:       newNotificationRepository(db),
		RefreshTokens:       newRefreshTokenRepository(db),
		PasswordResetTokens: newPasswordResetTokenRepository(db),
		Products:            newProductRepository(db),
		Actions:             newActionRepository(db),
		EquipmentTypes:      newEquipmentTypeRepository(db),
		Equipment:           newEquipmentRepository(db),
		ClientEquipment:     newClientEquipmentRepository(db),
		Tasks:               newTaskRepository(db),
		TaskEvents:          newTaskEventRepository(db),
		TaskTypes:           newTaskTypeRepository(db),
		ProductTypes:        newProductTypeRepository(db),
	}
}
