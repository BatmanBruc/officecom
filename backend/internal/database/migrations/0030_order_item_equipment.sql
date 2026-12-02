-- Задача заказа привязывается к оборудованию клиента.
ALTER TABLE order_items
    ADD COLUMN IF NOT EXISTS client_equipment_id bigint;

ALTER TABLE order_items
    ADD CONSTRAINT fk_order_items_client_equipment
    FOREIGN KEY (client_equipment_id) REFERENCES client_equipment (id)
    ON UPDATE CASCADE ON DELETE SET NULL;

ALTER TABLE order_items
    ADD COLUMN IF NOT EXISTS equipment_name text NOT NULL DEFAULT '';

ALTER TABLE order_items
    ADD COLUMN IF NOT EXISTS equipment_barcode text NOT NULL DEFAULT '';

CREATE INDEX IF NOT EXISTS idx_order_items_client_equipment
    ON order_items (client_equipment_id);
