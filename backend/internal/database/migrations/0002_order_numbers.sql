-- Заполняем человекочитаемый номер заказа из старого external_id.
UPDATE orders
SET number = external_id
WHERE (number IS NULL OR number = '') AND external_id <> '';
