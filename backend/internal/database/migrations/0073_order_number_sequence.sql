CREATE SEQUENCE IF NOT EXISTS order_number_seq START WITH 1 INCREMENT BY 1;

UPDATE orders
SET number = 'ORD-' || lpad(nextval('order_number_seq')::text, 6, '0')
WHERE COALESCE(number, '') = '';
