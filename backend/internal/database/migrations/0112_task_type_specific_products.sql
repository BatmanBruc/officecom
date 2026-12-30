ALTER TABLE task_type_products
    ADD COLUMN IF NOT EXISTS product_id uuid
    REFERENCES products(id) ON DELETE CASCADE;

CREATE INDEX IF NOT EXISTS idx_task_type_products_product_id
    ON task_type_products (product_id);
