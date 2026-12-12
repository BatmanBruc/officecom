-- Владелец оборудования: клиент или компания.
ALTER TABLE equipment
    ADD COLUMN IF NOT EXISTS owner_type varchar(20) NOT NULL DEFAULT 'company';
ALTER TABLE equipment
    ADD COLUMN IF NOT EXISTS product_id uuid REFERENCES products (id) ON UPDATE CASCADE ON DELETE SET NULL;

UPDATE equipment e
SET owner_type = 'client'
WHERE EXISTS (
    SELECT 1 FROM client_equipment ce WHERE ce.equipment_id = e.id
);

ALTER TABLE equipment
    DROP CONSTRAINT IF EXISTS chk_equipment_owner_type;
ALTER TABLE equipment
    ADD CONSTRAINT chk_equipment_owner_type CHECK (owner_type IN ('client', 'company'));

-- Конкретная единица оборудования, проданная в составе заказа.
ALTER TABLE order_products
    ADD COLUMN IF NOT EXISTS equipment_id bigint REFERENCES equipment (id) ON UPDATE CASCADE ON DELETE SET NULL;

CREATE INDEX IF NOT EXISTS idx_order_products_equipment ON order_products (equipment_id);
