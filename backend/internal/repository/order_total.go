package repository

import (
	"github.com/google/uuid"
	"gorm.io/gorm"

	"officecom/backend/internal/domain"
)

// recalculateOrderTotal — единственное место, где считается итог заказа.
// Все изменения состава заказа должны вызывать эту функцию внутри своей транзакции.
func recalculateOrderTotal(tx *gorm.DB, orderID uuid.UUID) error {
	var total float64
	if err := tx.Raw(`
		SELECT COALESCE(SUM(amount), 0)
		FROM (
			SELECT total_price AS amount
			FROM order_items
			WHERE order_id = ?

			UNION ALL

			SELECT ts.total_price AS amount
			FROM task_services ts
			JOIN tasks t ON t.id = ts.task_id
			WHERE t.order_id = ?

			UNION ALL

			SELECT tp.total_price AS amount
			FROM task_products tp
			JOIN tasks t ON t.id = tp.task_id
			WHERE t.order_id = ?

			UNION ALL

			SELECT op.total_price AS amount
			FROM order_products op
			WHERE op.order_id = ?
		) parts
	`, orderID, orderID, orderID, orderID).Scan(&total).Error; err != nil {
		return err
	}

	return tx.Model(&domain.Order{}).
		Where("id = ?", orderID).
		Update("total_price", total).
		Error
}
