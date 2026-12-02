-- Номенклатура оборудования: типы, поля, варианты и экземпляры.

CREATE TABLE IF NOT EXISTS equipment_types (
    id bigserial PRIMARY KEY,
    code text NOT NULL UNIQUE,
    name text NOT NULL,
    description text,
    created_at timestamptz NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS equipment_type_fields (
    id bigserial PRIMARY KEY,
    type_id bigint NOT NULL REFERENCES equipment_types (id) ON DELETE CASCADE,
    field_key text NOT NULL,
    label text NOT NULL,
    data_type text NOT NULL CHECK (data_type IN ('text', 'int', 'number', 'date', 'bool')),
    required boolean NOT NULL DEFAULT false,
    allow_custom boolean NOT NULL DEFAULT true,
    sort_order integer NOT NULL DEFAULT 0,
    is_active boolean NOT NULL DEFAULT true,
    created_at timestamptz NOT NULL DEFAULT NOW(),
    UNIQUE (type_id, field_key)
);

CREATE INDEX IF NOT EXISTS idx_equipment_type_fields_type_id
    ON equipment_type_fields (type_id);
CREATE INDEX IF NOT EXISTS idx_equipment_type_fields_active
    ON equipment_type_fields (type_id, is_active, sort_order);

CREATE TABLE IF NOT EXISTS equipment_field_options (
    id bigserial PRIMARY KEY,
    field_id bigint NOT NULL REFERENCES equipment_type_fields (id) ON DELETE CASCADE,
    parent_id bigint REFERENCES equipment_field_options (id) ON DELETE CASCADE,
    value text NOT NULL,
    label text NOT NULL,
    sort_order integer NOT NULL DEFAULT 0,
    is_active boolean NOT NULL DEFAULT true,
    meta jsonb NOT NULL DEFAULT '{}'::jsonb,
    UNIQUE (field_id, parent_id, value)
);

CREATE INDEX IF NOT EXISTS idx_equipment_field_options_field_id
    ON equipment_field_options (field_id, is_active, sort_order);
CREATE INDEX IF NOT EXISTS idx_equipment_field_options_parent_id
    ON equipment_field_options (parent_id, is_active, sort_order);

CREATE TABLE IF NOT EXISTS equipment (
    id bigserial PRIMARY KEY,
    type_id bigint NOT NULL REFERENCES equipment_types (id) ON DELETE RESTRICT,
    inventory_no text NOT NULL UNIQUE,
    attributes jsonb NOT NULL DEFAULT '{}'::jsonb,
    created_at timestamptz NOT NULL DEFAULT NOW(),
    updated_at timestamptz NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_equipment_type_id ON equipment (type_id);
CREATE INDEX IF NOT EXISTS idx_equipment_inventory_no ON equipment (inventory_no);
