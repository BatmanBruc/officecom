-- Подстраховка для старых задач: переносим оборудование задач в оборудование заказа.
INSERT INTO order_equipments (
    id, order_id, name, model, barcode, serial_number, comment, created_at, updated_at
)
SELECT
    gen_random_uuid(),
    t.order_id,
    COALESCE(NULLIF(te.equipment_name, ''), te.equipment_barcode),
    '',
    te.equipment_barcode,
    '',
    'Добавлено из задачи',
    NOW(),
    NOW()
FROM task_equipment te
JOIN tasks t ON t.id = te.task_id
WHERE te.equipment_barcode <> ''
  AND NOT EXISTS (
      SELECT 1
      FROM order_equipments oe
      WHERE oe.order_id = t.order_id
        AND oe.barcode = te.equipment_barcode
  );
