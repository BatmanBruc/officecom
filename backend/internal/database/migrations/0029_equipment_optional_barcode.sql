-- Инвентарный номер больше не используется; штрихкод необязателен.
DROP INDEX IF EXISTS idx_equipment_inventory_no;

ALTER TABLE equipment
    DROP COLUMN IF EXISTS inventory_no;

ALTER TABLE equipment
    ALTER COLUMN barcode DROP NOT NULL;
