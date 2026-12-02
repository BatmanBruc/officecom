-- Комплектующие картриджей.

CREATE TABLE IF NOT EXISTS components (
    id uuid NOT NULL,
    name varchar(200) NOT NULL,
    price bigint NOT NULL DEFAULT 0,
    manufacturer varchar(200),
    vendor varchar(200),
    created_at timestamptz,
    updated_at timestamptz,
    CONSTRAINT components_pkey PRIMARY KEY (id)
);

CREATE INDEX IF NOT EXISTS idx_components_name ON components (name);
CREATE INDEX IF NOT EXISTS idx_components_manufacturer ON components (manufacturer);
CREATE INDEX IF NOT EXISTS idx_components_vendor ON components (vendor);
