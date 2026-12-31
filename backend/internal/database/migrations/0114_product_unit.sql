ALTER TABLE products
    ADD COLUMN IF NOT EXISTS unit varchar(30) NOT NULL DEFAULT 'шт';

ALTER TABLE task_products
    ADD COLUMN IF NOT EXISTS unit varchar(30) NOT NULL DEFAULT 'шт';

ALTER TABLE order_products
    ADD COLUMN IF NOT EXISTS unit varchar(30) NOT NULL DEFAULT 'шт';
