-- Оборудование, закреплённое за клиентом.

CREATE TABLE IF NOT EXISTS client_equipment (
    id bigserial PRIMARY KEY,
    barcode text NOT NULL UNIQUE,
    equipment_id bigint NOT NULL REFERENCES equipment (id) ON DELETE CASCADE,
    client_id uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    created_at timestamptz NOT NULL DEFAULT NOW(),
    updated_at timestamptz NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_client_equipment_equipment_id
    ON client_equipment (equipment_id);
CREATE INDEX IF NOT EXISTS idx_client_equipment_client_id
    ON client_equipment (client_id);
