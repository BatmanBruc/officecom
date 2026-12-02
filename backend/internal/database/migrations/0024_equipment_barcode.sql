-- Штрихкод экземпляра оборудования.
ALTER TABLE equipment ADD COLUMN IF NOT EXISTS barcode text;

UPDATE equipment SET barcode = inventory_no WHERE barcode IS NULL OR barcode = '';

ALTER TABLE equipment ALTER COLUMN barcode SET NOT NULL;

CREATE UNIQUE INDEX IF NOT EXISTS idx_equipment_barcode ON equipment (barcode);
