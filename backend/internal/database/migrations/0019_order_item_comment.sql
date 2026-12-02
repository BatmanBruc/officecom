-- Общий комментарий клиента к услуге в позиции заказа.
ALTER TABLE order_items
    ADD COLUMN IF NOT EXISTS comment text;
