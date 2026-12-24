ALTER TABLE order_equipments
ADD COLUMN IF NOT EXISTS type_id BIGINT;

ALTER TABLE order_equipments
ADD CONSTRAINT fk_order_equipments_type
FOREIGN KEY (type_id) REFERENCES equipment_types (id) ON DELETE SET NULL;

CREATE INDEX IF NOT EXISTS idx_order_equipments_type_id ON order_equipments (type_id);
