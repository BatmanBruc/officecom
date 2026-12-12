-- Задача может содержать несколько единиц оборудования, услуг и товаров.
CREATE TABLE IF NOT EXISTS task_equipment (
    id bigserial PRIMARY KEY,
    task_id uuid NOT NULL REFERENCES tasks (id) ON UPDATE CASCADE ON DELETE CASCADE,
    client_equipment_id bigint REFERENCES client_equipment (id) ON UPDATE CASCADE ON DELETE SET NULL,
    equipment_name text NOT NULL DEFAULT '',
    equipment_barcode text NOT NULL DEFAULT '',
    UNIQUE (task_id, client_equipment_id)
);

CREATE INDEX IF NOT EXISTS idx_task_equipment_task_id ON task_equipment (task_id);
CREATE INDEX IF NOT EXISTS idx_task_equipment_client_equipment_id
    ON task_equipment (client_equipment_id);

CREATE TABLE IF NOT EXISTS task_services (
    id bigserial PRIMARY KEY,
    task_id uuid NOT NULL REFERENCES tasks (id) ON UPDATE CASCADE ON DELETE CASCADE,
    service_id uuid NOT NULL REFERENCES services (id) ON UPDATE CASCADE ON DELETE RESTRICT,
    client_equipment_id bigint REFERENCES client_equipment (id) ON UPDATE CASCADE ON DELETE SET NULL,
    service_name varchar(200) NOT NULL,
    quantity integer NOT NULL DEFAULT 1 CHECK (quantity > 0),
    unit_price numeric(12,2) NOT NULL DEFAULT 0,
    total_price numeric(12,2) NOT NULL DEFAULT 0,
    initial_unit_price numeric(12,2) NOT NULL DEFAULT 0,
    price_adjustment_comment text NOT NULL DEFAULT '',
    price_adjusted_at timestamptz
);

CREATE INDEX IF NOT EXISTS idx_task_services_task_id ON task_services (task_id);
CREATE INDEX IF NOT EXISTS idx_task_services_service_id ON task_services (service_id);
CREATE INDEX IF NOT EXISTS idx_task_services_client_equipment_id
    ON task_services (client_equipment_id);

CREATE TABLE IF NOT EXISTS task_products (
    id bigserial PRIMARY KEY,
    task_id uuid NOT NULL REFERENCES tasks (id) ON UPDATE CASCADE ON DELETE CASCADE,
    product_id uuid REFERENCES products (id) ON UPDATE CASCADE ON DELETE SET NULL,
    product_name varchar(200) NOT NULL,
    quantity integer NOT NULL DEFAULT 1 CHECK (quantity > 0),
    unit_price numeric(12,2) NOT NULL DEFAULT 0,
    total_price numeric(12,2) NOT NULL DEFAULT 0
);

CREATE INDEX IF NOT EXISTS idx_task_products_task_id ON task_products (task_id);
CREATE INDEX IF NOT EXISTS idx_task_products_product_id ON task_products (product_id);

-- Переносим старые одиночные связи задачи в связующие таблицы.
INSERT INTO task_equipment (task_id, client_equipment_id, equipment_name, equipment_barcode)
SELECT id, client_equipment_id, equipment_name, equipment_barcode
FROM tasks
WHERE client_equipment_id IS NOT NULL
ON CONFLICT DO NOTHING;

INSERT INTO task_services (
    task_id, service_id, service_name, quantity, unit_price, total_price,
    initial_unit_price
)
SELECT
    t.id,
    t.service_id,
    t.service_name,
    t.quantity,
    COALESCE(s.base_price, 0),
    COALESCE(s.base_price, 0) * t.quantity,
    COALESCE(s.base_price, 0)
FROM tasks t
JOIN services s ON s.id = t.service_id;

ALTER TABLE tasks
    DROP COLUMN IF EXISTS service_id,
    DROP COLUMN IF EXISTS client_equipment_id,
    DROP COLUMN IF EXISTS service_name,
    DROP COLUMN IF EXISTS technical_doc_url,
    DROP COLUMN IF EXISTS task_group,
    DROP COLUMN IF EXISTS options,
    DROP COLUMN IF EXISTS equipment_name,
    DROP COLUMN IF EXISTS equipment_barcode,
    DROP COLUMN IF EXISTS quantity;
