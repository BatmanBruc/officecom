-- Частичный возврат: учитываем фактически оплаченную и возвращённую сумму.
ALTER TABLE orders
    ADD COLUMN IF NOT EXISTS paid_amount numeric(12,2) NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS refunded_amount numeric(12,2) NOT NULL DEFAULT 0;

UPDATE orders o
SET refunded_amount = COALESCE((
    SELECT SUM(r.amount)
    FROM order_returns r
    WHERE r.order_id = o.id AND r.final = true
), 0);

UPDATE orders
SET paid_amount = total_price + refunded_amount
WHERE payment_status IN ('paid', 'refunded')
  AND paid_amount = 0;

UPDATE orders
SET refunded_amount = paid_amount
WHERE payment_status = 'refunded'
  AND paid_amount > 0
  AND refunded_amount = 0;

UPDATE orders
SET payment_status = CASE
    WHEN paid_amount > 0 AND refunded_amount >= paid_amount THEN 'refunded'
    WHEN paid_amount > 0 AND refunded_amount > 0 THEN 'partial_refunded'
    ELSE payment_status
END
WHERE payment_status IN ('paid', 'refunded');

ALTER TABLE orders DROP CONSTRAINT IF EXISTS chk_orders_payment_status;
ALTER TABLE orders DROP CONSTRAINT IF EXISTS orders_payment_status_check;

ALTER TABLE orders
    ADD CONSTRAINT chk_orders_payment_status
    CHECK (payment_status IN ('unpaid', 'paid', 'partial_refunded', 'refunded'));
