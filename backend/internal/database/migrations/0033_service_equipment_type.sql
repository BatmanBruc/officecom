-- Услуга может требовать определённый тип оборудования для задачи.
ALTER TABLE services
    ADD COLUMN IF NOT EXISTS equipment_type_id bigint;

ALTER TABLE services
    DROP CONSTRAINT IF EXISTS fk_services_equipment_type;

ALTER TABLE services
    ADD CONSTRAINT fk_services_equipment_type
    FOREIGN KEY (equipment_type_id) REFERENCES equipment_types (id)
    ON UPDATE CASCADE ON DELETE SET NULL;

CREATE INDEX IF NOT EXISTS idx_services_equipment_type
    ON services (equipment_type_id);

UPDATE services
SET equipment_type_id = (SELECT id FROM equipment_types WHERE code = 'cartridge')
WHERE equipment_type_id IS NULL
  AND slug LIKE 'cartridge-%';
