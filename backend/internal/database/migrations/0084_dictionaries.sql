CREATE TABLE IF NOT EXISTS dictionary_kinds (
    id BIGSERIAL PRIMARY KEY,
    slug TEXT NOT NULL UNIQUE,
    name TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS dictionary_items (
    id BIGSERIAL PRIMARY KEY,
    kind_id BIGINT NOT NULL REFERENCES dictionary_kinds (id) ON DELETE CASCADE,
    parent_id BIGINT REFERENCES dictionary_items (id) ON DELETE SET NULL,
    value TEXT NOT NULL,
    label TEXT NOT NULL,
    sort_order INTEGER NOT NULL DEFAULT 0,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    meta JSONB NOT NULL DEFAULT '{}',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_dictionary_items_kind_value
    ON dictionary_items (kind_id, value);

CREATE INDEX IF NOT EXISTS idx_dictionary_items_kind_order
    ON dictionary_items (kind_id, is_active, sort_order);

CREATE INDEX IF NOT EXISTS idx_dictionary_items_parent
    ON dictionary_items (parent_id);
