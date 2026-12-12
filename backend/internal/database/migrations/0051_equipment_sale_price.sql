-- Продажа оборудования без создания отдельного товара.
ALTER TABLE equipment
    ADD COLUMN IF NOT EXISTS sale_price numeric(12,2) NOT NULL DEFAULT 0;

ALTER TABLE equipment
    DROP COLUMN IF EXISTS product_id;

ALTER TABLE order_products
    ALTER COLUMN product_id DROP NOT NULL;

ALTER TABLE order_products
    ADD CONSTRAINT chk_order_products_source
    CHECK (product_id IS NOT NULL OR equipment_id IS NOT NULL);
