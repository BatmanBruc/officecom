CREATE TABLE IF NOT EXISTS equipment_exemplars (
    id BIGSERIAL PRIMARY KEY,
    type_id BIGINT NOT NULL REFERENCES equipment_types (id) ON UPDATE CASCADE ON DELETE CASCADE,
    name TEXT NOT NULL,
    attributes JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_equipment_exemplars_type_id
    ON equipment_exemplars (type_id);

CREATE INDEX IF NOT EXISTS idx_equipment_exemplars_name
    ON equipment_exemplars (name);
