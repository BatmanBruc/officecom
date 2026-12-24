ALTER TABLE equipment_types
ADD COLUMN IF NOT EXISTS external_id TEXT NOT NULL DEFAULT '';

ALTER TABLE products
ADD COLUMN IF NOT EXISTS external_id TEXT NOT NULL DEFAULT '';

CREATE INDEX IF NOT EXISTS idx_equipment_types_external_id ON equipment_types (external_id);
CREATE INDEX IF NOT EXISTS idx_products_external_id ON products (external_id);
