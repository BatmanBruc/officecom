-- Картриджи и записи их обслуживания.

CREATE TABLE IF NOT EXISTS cartridges (
    id uuid NOT NULL,
    barcode varchar(200) NOT NULL,
    number varchar(100),
    manufacturer varchar(200),
    vendor varchar(200),
    model varchar(200),
    volume varchar(100),
    created_at timestamptz,
    updated_at timestamptz,
    CONSTRAINT cartridges_pkey PRIMARY KEY (id)
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_cartridges_barcode ON cartridges (barcode);
CREATE INDEX IF NOT EXISTS idx_cartridges_number ON cartridges (number);

CREATE TABLE IF NOT EXISTS cartridge_maintenances (
    id uuid NOT NULL,
    cartridge_id uuid NOT NULL,
    actions text,
    components text,
    received_at date NOT NULL,
    due_date date,
    created_at timestamptz,
    updated_at timestamptz,
    CONSTRAINT cartridge_maintenances_pkey PRIMARY KEY (id),
    CONSTRAINT fk_cartridge_maintenances_cartridge
        FOREIGN KEY (cartridge_id) REFERENCES cartridges (id)
        ON UPDATE CASCADE ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_cartridge_maintenances_cartridge_id
    ON cartridge_maintenances (cartridge_id);
CREATE INDEX IF NOT EXISTS idx_cartridge_maintenances_received_at
    ON cartridge_maintenances (received_at);
CREATE INDEX IF NOT EXISTS idx_cartridge_maintenances_due_date
    ON cartridge_maintenances (due_date);
