-- Задачи — самостоятельные рабочие единицы заказа.
CREATE TABLE IF NOT EXISTS tasks (
    id uuid PRIMARY KEY,
    order_id uuid NOT NULL REFERENCES orders (id) ON DELETE CASCADE,
    service_id uuid NOT NULL REFERENCES services (id) ON UPDATE CASCADE ON DELETE RESTRICT,
    client_equipment_id bigint REFERENCES client_equipment (id) ON UPDATE CASCADE ON DELETE SET NULL,
    service_name varchar(200) NOT NULL,
    technical_doc_url varchar(500) NOT NULL DEFAULT '',
    task_group text NOT NULL DEFAULT '',
    options jsonb NOT NULL DEFAULT '[]'::jsonb,
    equipment_name text NOT NULL DEFAULT '',
    equipment_barcode text NOT NULL DEFAULT '',
    engineer_id uuid REFERENCES users (id) ON UPDATE CASCADE ON DELETE SET NULL,
    status text NOT NULL DEFAULT 'new'
        CHECK (status IN ('new', 'assigned', 'in_progress', 'done', 'canceled')),
    quantity integer NOT NULL DEFAULT 1 CHECK (quantity > 0),
    unit_price numeric(12,2) NOT NULL DEFAULT 0,
    total_price numeric(12,2) NOT NULL DEFAULT 0,
    initial_unit_price numeric(12,2) NOT NULL DEFAULT 0,
    price_adjustment_comment text NOT NULL DEFAULT '',
    price_adjusted_at timestamptz,
    client_comment text NOT NULL DEFAULT '',
    work_done text NOT NULL DEFAULT '',
    due_date timestamptz,
    completed_at timestamptz,
    position integer NOT NULL DEFAULT 0,
    created_at timestamptz NOT NULL DEFAULT NOW(),
    updated_at timestamptz NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_tasks_order_id ON tasks (order_id);
CREATE INDEX IF NOT EXISTS idx_tasks_engineer_id ON tasks (engineer_id);
CREATE INDEX IF NOT EXISTS idx_tasks_status ON tasks (status);
CREATE INDEX IF NOT EXISTS idx_tasks_client_equipment_id ON tasks (client_equipment_id);
CREATE UNIQUE INDEX IF NOT EXISTS uq_tasks_order_equipment
    ON tasks (order_id, client_equipment_id)
    WHERE client_equipment_id IS NOT NULL;

-- Переносим существующие позиции заказов в задачи.
INSERT INTO tasks (
    id, order_id, service_id, service_name, technical_doc_url, task_group,
    options, equipment_name, equipment_barcode, engineer_id, status,
    quantity, unit_price, total_price, initial_unit_price,
    price_adjustment_comment, price_adjusted_at, client_comment,
    work_done, completed_at, position, created_at, updated_at
)
SELECT
    oi.id,
    oi.order_id,
    oi.service_id,
    oi.service_name,
    COALESCE(oi.technical_doc_url, ''),
    CASE WHEN s.slug LIKE 'cartridge-%' THEN 'cartridge' ELSE '' END,
    oi.options,
    '',
    '',
    o.engineer_id,
    CASE
        WHEN oi.completed_at IS NOT NULL THEN 'done'
        WHEN o.status = 'canceled' THEN 'canceled'
        WHEN o.status = 'in_work' THEN 'in_progress'
        WHEN o.engineer_id IS NOT NULL THEN 'assigned'
        ELSE 'new'
    END,
    oi.quantity,
    oi.unit_price,
    oi.total_price,
    oi.initial_unit_price,
    COALESCE(oi.price_adjustment_comment, ''),
    oi.price_adjusted_at,
    COALESCE(oi.comment, ''),
    COALESCE(oi.work_done, ''),
    oi.completed_at,
    oi.position,
    COALESCE(oi.created_at, NOW()),
    COALESCE(oi.updated_at, NOW())
FROM order_items oi
JOIN orders o ON o.id = oi.order_id
JOIN services s ON s.id = oi.service_id
ON CONFLICT (id) DO NOTHING;
