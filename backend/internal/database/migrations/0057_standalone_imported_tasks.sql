-- Импортированные записи — самостоятельные задачи без заказа.
ALTER TABLE tasks DROP CONSTRAINT IF EXISTS tasks_order_id_fkey;
ALTER TABLE tasks DROP CONSTRAINT IF EXISTS fk_tasks_order;
ALTER TABLE tasks ALTER COLUMN order_id DROP NOT NULL;
ALTER TABLE tasks
    ADD CONSTRAINT fk_tasks_order
    FOREIGN KEY (order_id) REFERENCES orders (id)
    ON UPDATE CASCADE ON DELETE SET NULL;

ALTER TABLE tasks
    ADD COLUMN IF NOT EXISTS external_id text,
    ADD COLUMN IF NOT EXISTS external_number text NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS external_status_code integer NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS client_name text NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS client_phone text NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS master text NOT NULL DEFAULT '';

UPDATE tasks t
SET external_id = o.external_id,
    external_number = COALESCE(o.number, ''),
    external_status_code = COALESCE(o.external_status_code, 0),
    client_name = COALESCE(o.contact_name, ''),
    client_phone = COALESCE(o.contact_phone, ''),
    master = COALESCE(o.master, ''),
    order_id = NULL
FROM orders o
WHERE t.order_id = o.id
  AND COALESCE(o.external_id, '') <> ''
  AND t.task_type_name = 'Импортированный заказ';

UPDATE tasks
SET order_id = NULL
WHERE COALESCE(external_id, '') <> '';

DELETE FROM orders
WHERE COALESCE(external_id, '') <> '';

CREATE UNIQUE INDEX IF NOT EXISTS uq_tasks_external_id
    ON tasks (external_id)
    WHERE external_id IS NOT NULL AND external_id <> '';
