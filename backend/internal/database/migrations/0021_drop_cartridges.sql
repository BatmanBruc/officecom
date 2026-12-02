-- Удаление старой подсистемы картриджей.
ALTER TABLE order_items DROP CONSTRAINT IF EXISTS fk_order_items_cartridge;
DROP INDEX IF EXISTS idx_order_items_cartridge_id;
ALTER TABLE order_items DROP COLUMN IF EXISTS cartridge_id;

DROP TABLE IF EXISTS cartridge_maintenances CASCADE;
DROP TABLE IF EXISTS cartridges CASCADE;
