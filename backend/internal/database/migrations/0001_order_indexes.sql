-- Индексы для списка, поиска и сортировки заказов.
CREATE INDEX IF NOT EXISTS idx_orders_status_created_at ON orders (status, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_orders_created_at ON orders (created_at DESC);
CREATE INDEX IF NOT EXISTS idx_orders_number ON orders (number);
CREATE INDEX IF NOT EXISTS idx_orders_external_id ON orders (external_id);
CREATE INDEX IF NOT EXISTS idx_orders_client_id ON orders (client_id);
CREATE INDEX IF NOT EXISTS idx_orders_manager_id ON orders (manager_id);
CREATE INDEX IF NOT EXISTS idx_orders_engineer_id ON orders (engineer_id);
CREATE INDEX IF NOT EXISTS idx_orders_payment_status ON orders (payment_status);
CREATE INDEX IF NOT EXISTS idx_orders_is_asap ON orders (is_asap);
CREATE INDEX IF NOT EXISTS idx_orders_contact_phone ON orders (contact_phone);
