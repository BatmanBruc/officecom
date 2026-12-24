ALTER TABLE equipment_type_fields
ADD COLUMN IF NOT EXISTS options_kind TEXT NOT NULL DEFAULT '';
