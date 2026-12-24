ALTER TABLE equipment_type_fields
ADD COLUMN IF NOT EXISTS scope TEXT NOT NULL DEFAULT 'both';

ALTER TABLE equipment_type_fields
DROP CONSTRAINT IF EXISTS equipment_type_fields_scope_check;

ALTER TABLE equipment_type_fields
ADD CONSTRAINT equipment_type_fields_scope_check
CHECK (scope IN ('equipment', 'product', 'both'));
