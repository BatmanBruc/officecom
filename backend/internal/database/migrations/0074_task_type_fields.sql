ALTER TABLE tasks
    ADD COLUMN IF NOT EXISTS attributes jsonb NOT NULL DEFAULT '{}'::jsonb;

CREATE TABLE IF NOT EXISTS task_type_fields (
    id uuid PRIMARY KEY,
    task_type_id uuid NOT NULL REFERENCES task_types (id) ON UPDATE CASCADE ON DELETE CASCADE,
    field_key text NOT NULL,
    label text NOT NULL,
    data_type text NOT NULL DEFAULT 'text',
    required boolean NOT NULL DEFAULT FALSE,
    sort_order integer NOT NULL DEFAULT 0,
    is_active boolean NOT NULL DEFAULT TRUE,
    created_at timestamptz NOT NULL DEFAULT NOW(),
    updated_at timestamptz NOT NULL DEFAULT NOW(),
    UNIQUE (task_type_id, field_key)
);

CREATE INDEX IF NOT EXISTS idx_task_type_fields_type
    ON task_type_fields (task_type_id, sort_order, created_at);

CREATE TABLE IF NOT EXISTS task_type_field_options (
    id uuid PRIMARY KEY,
    field_id uuid NOT NULL REFERENCES task_type_fields (id) ON UPDATE CASCADE ON DELETE CASCADE,
    value text NOT NULL,
    label text NOT NULL,
    sort_order integer NOT NULL DEFAULT 0,
    is_active boolean NOT NULL DEFAULT TRUE,
    created_at timestamptz NOT NULL DEFAULT NOW(),
    UNIQUE (field_id, value)
);

CREATE INDEX IF NOT EXISTS idx_task_type_field_options_field
    ON task_type_field_options (field_id, sort_order, created_at);
