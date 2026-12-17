-- Импортированные заказы становятся задачами, чтобы работать с ними в списке задач.
INSERT INTO tasks (
    id, order_id, task_type_name, status, position, created_at, updated_at
)
SELECT
    gen_random_uuid(),
    o.id,
    'Импортированный заказ',
    CASE
        WHEN o.status IN ('ready', 'completed') THEN 'done'
        ELSE 'created'
    END,
    0,
    COALESCE(o.created_at, NOW()),
    COALESCE(o.updated_at, NOW())
FROM orders o
WHERE COALESCE(o.external_id, '') <> ''
  AND NOT EXISTS (
      SELECT 1
      FROM tasks t
      WHERE t.order_id = o.id
        AND t.task_type_id IS NULL
        AND t.task_type_name = 'Импортированный заказ'
  );

INSERT INTO task_equipment (task_id, equipment_name, equipment_barcode)
SELECT t.id, oe.name, oe.barcode
FROM tasks t
JOIN order_equipments oe ON oe.order_id = t.order_id
WHERE t.task_type_id IS NULL
  AND t.task_type_name = 'Импортированный заказ'
  AND NOT EXISTS (
      SELECT 1
      FROM task_equipment te
      WHERE te.task_id = t.id
        AND te.equipment_barcode = oe.barcode
  );
