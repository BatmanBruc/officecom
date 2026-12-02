-- Переход на новые коды статусов заказов.
ALTER TABLE orders DROP CONSTRAINT IF EXISTS chk_orders_status;
ALTER TABLE orders DROP CONSTRAINT IF EXISTS orders_status_check;

UPDATE orders
SET status = CASE status
    WHEN 'in_progress' THEN 'in_work'
    WHEN 'completed' THEN 'ready'
    WHEN 'canceled' THEN 'return_to_client'
    ELSE status
END;

UPDATE order_status_histories
SET status = CASE status
    WHEN 'in_progress' THEN 'in_work'
    WHEN 'completed' THEN 'ready'
    WHEN 'canceled' THEN 'return_to_client'
    ELSE status
END;

ALTER TABLE orders ADD CONSTRAINT chk_orders_status CHECK (
    status IN (
        'new', 'ready_for_work', 'waiting', 'return_to_client',
        'issued', 'ready', 'return_from_client', 'in_work'
    )
);
