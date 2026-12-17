-- Онлайн-оплаты нет: способ оплаты заказа всегда наличные.
UPDATE orders
SET payment_method = 'cash'
WHERE payment_method <> 'cash';

ALTER TABLE orders DROP CONSTRAINT IF EXISTS chk_orders_payment_method;
ALTER TABLE orders DROP CONSTRAINT IF EXISTS orders_payment_method_check;

ALTER TABLE orders
    ADD CONSTRAINT chk_orders_payment_method
    CHECK (payment_method = 'cash');
