-- Товары типа toner не входят в стоимость заказа.
WITH order_totals AS (
    SELECT
        o.id,
        o.paid_amount,
        COALESCE((
            SELECT SUM(r.amount)
            FROM order_returns r
            WHERE r.order_id = o.id AND r.final = TRUE
        ), 0) AS refunded,
        COALESCE((
            SELECT SUM(parts.amount)
            FROM (
                SELECT oi.total_price AS amount
                FROM order_items oi
                WHERE oi.order_id = o.id

                UNION ALL

                SELECT ts.total_price AS amount
                FROM task_services ts
                JOIN tasks t ON t.id = ts.task_id
                WHERE t.order_id = o.id

                UNION ALL

                SELECT tp.total_price AS amount
                FROM task_products tp
                JOIN tasks t ON t.id = tp.task_id
                LEFT JOIN equipment_types et ON et.id = tp.product_type_id
                LEFT JOIN products p ON p.id = tp.product_id
                LEFT JOIN equipment_types pet ON pet.id = p.product_type_id
                WHERE t.order_id = o.id
                  AND COALESCE(et.code, '') <> 'toner'
                  AND COALESCE(pet.code, '') <> 'toner'

                UNION ALL

                SELECT op.total_price AS amount
                FROM order_products op
                LEFT JOIN products p ON p.id = op.product_id
                LEFT JOIN equipment_types et ON et.id = p.product_type_id
                WHERE op.order_id = o.id
                  AND COALESCE(et.code, '') <> 'toner'
            ) parts
        ), 0) AS base
    FROM orders o
),
calculated AS (
    SELECT
        id,
        paid_amount,
        refunded,
        GREATEST(base - refunded, 0) AS total
    FROM order_totals
)
UPDATE orders o
SET total_price = c.total,
    refunded_amount = c.refunded,
    payment_status = CASE
        WHEN c.paid_amount > 0 AND c.refunded >= c.paid_amount THEN 'refunded'
        WHEN c.paid_amount > 0 AND c.refunded > 0 THEN 'partial_refunded'
        WHEN c.paid_amount > 0 THEN 'paid'
        ELSE o.payment_status
    END
FROM calculated c
WHERE o.id = c.id;
