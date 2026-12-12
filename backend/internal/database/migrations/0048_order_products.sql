-- Товары, добавленные в заказ отдельно от задач.
CREATE TABLE IF NOT EXISTS order_products (
    id uuid PRIMARY KEY,
    order_id uuid NOT NULL REFERENCES orders (id) ON UPDATE CASCADE ON DELETE CASCADE,
    product_id uuid NOT NULL REFERENCES products (id) ON UPDATE CASCADE ON DELETE RESTRICT,
    product_name text NOT NULL DEFAULT '',
    quantity int NOT NULL DEFAULT 1 CHECK (quantity > 0),
    unit_price numeric(12,2) NOT NULL DEFAULT 0,
    total_price numeric(12,2) NOT NULL DEFAULT 0,
    created_by uuid REFERENCES users (id) ON UPDATE CASCADE ON DELETE SET NULL,
    created_at timestamptz NOT NULL DEFAULT NOW(),
    updated_at timestamptz NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_order_products_order ON order_products (order_id);
