-- Обычная задача может содержать оборудование (необязательно).
INSERT INTO task_type_equipment (
    id, task_type_id, equipment_type_id, min_quantity, max_quantity, sort_order
)
SELECT
    gen_random_uuid(),
    tt.id,
    et.id,
    0,
    10,
    et.id
FROM task_types tt
CROSS JOIN equipment_types et
WHERE tt.code = 'ordinary'
ON CONFLICT (task_type_id, equipment_type_id) DO NOTHING;
