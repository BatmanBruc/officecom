-- Наименование оборудования и значения по умолчанию для существующих записей.
ALTER TABLE equipment
    ADD COLUMN IF NOT EXISTS name text NOT NULL DEFAULT '';

UPDATE equipment e
SET name = et.name || '#' || e.id
FROM equipment_types et
WHERE et.id = e.type_id
  AND (e.name IS NULL OR e.name = '');
