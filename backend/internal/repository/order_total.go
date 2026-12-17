package repository

import (
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// recalculateOrderTotal — единственное место, где считается итог заказа.
// Все изменения состава заказа должны вызывать эту функцию внутри своей транзакции.
func recalculateOrderTotal(tx *gorm.DB, orderID uuid.UUID) error {
	var base float64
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
	`, orderID, orderID, orderID, orderID).Scan(&base).Error; err != nil {
		return err
	}

	var refunded float64
	if err := tx.Raw(`
		SELECT COALESCE(SUM(amount), 0)
		FROM order_returns
		WHERE order_id = ? AND final = true
	`, orderID).Scan(&refunded).Error; err != nil {
		return err
	}

	total := base - refunded
	if total < 0 {
		total = 0
	}

	return tx.Exec(`
		UPDATE orders
		SET total_price = ?,
		    refunded_amount = ?,
		    payment_status = CASE
		        WHEN paid_amount > 0 AND ? >= paid_amount THEN 'refunded'
		        WHEN paid_amount > 0 AND ? > 0 THEN 'partial_refunded'
		        WHEN paid_amount > 0 THEN 'paid'
		        ELSE payment_status
		    END
		WHERE id = ?
	`, total, refunded, refunded, refunded, orderID).Error
}
