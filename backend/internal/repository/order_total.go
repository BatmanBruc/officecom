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
			LEFT JOIN equipment_types et ON et.id = tp.product_type_id
			LEFT JOIN products p ON p.id = tp.product_id
			LEFT JOIN equipment_types pet ON pet.id = p.product_type_id
			WHERE t.order_id = ?
			  AND COALESCE(et.code, '') <> 'toner'
			  AND COALESCE(pet.code, '') <> 'toner'

			UNION ALL

			SELECT op.total_price AS amount
			FROM order_products op
			LEFT JOIN products p ON p.id = op.product_id
			LEFT JOIN equipment_types et ON et.id = p.product_type_id
			WHERE op.order_id = ?
			  AND COALESCE(et.code, '') <> 'toner'

			UNION ALL

			SELECT oec.amount AS amount
			FROM order_extra_charges oec
			WHERE oec.order_id = ?
		) parts
	`, orderID, orderID, orderID, orderID, orderID).Scan(&base).Error; err != nil {
		return err
	}

	var returned float64
	if err := tx.Raw(`
		SELECT COALESCE(SUM(amount), 0)
		FROM order_returns
		WHERE order_id = ? AND final = true
	`, orderID).Scan(&returned).Error; err != nil {
		return err
	}
	var extraRefunded float64
	if err := tx.Raw(`
		SELECT COALESCE(SUM(amount), 0)
		FROM order_payment_operations
		WHERE order_id = ? AND kind = 'refund'
	`, orderID).Scan(&extraRefunded).Error; err != nil {
		return err
	}
	refunded := returned + extraRefunded

	total := base - returned
	if total < 0 {
		total = 0
	}

	return tx.Exec(`
		UPDATE orders
		SET total_price = ?,
		    refunded_amount = ?,
		    payment_status = CASE
		        WHEN paid_amount > 0 AND ? >= paid_amount THEN 'refunded'
		        WHEN paid_amount - ? < ? THEN
		            CASE
		                WHEN paid_amount - ? > 0 THEN 'partially_paid'
		                ELSE 'unpaid'
		            END
		        WHEN paid_amount > 0 AND ? > 0 THEN 'partial_refunded'
		        WHEN paid_amount > 0 THEN 'paid'
		        ELSE 'unpaid'
		    END
		WHERE id = ?
	`, total, refunded, refunded, refunded, total, refunded, refunded, orderID).Error
}
