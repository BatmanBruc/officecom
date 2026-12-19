-- Общая задача: можно добавлять услуги из каталога (необязательно).
INSERT INTO task_type_service_groups (
    id, task_type_id, code, name, min_select, max_select, sort_order
)
SELECT
    '33333333-3333-4333-8333-333333333333'::uuid,
    id,
    'services',
    'Услуги',
    0,
    100,
    0
FROM task_types
WHERE code = 'ordinary'
ON CONFLICT (task_type_id, code) DO UPDATE
SET name = EXCLUDED.name,
    min_select = EXCLUDED.min_select,
    max_select = EXCLUDED.max_select;

INSERT INTO task_type_services (
    id, task_type_id, group_id, service_id, quantity, is_default, sort_order
)
SELECT
    gen_random_uuid(),
    tt.id,
    g.id,
    s.id,
    1,
    false,
    s.sort_order
FROM task_types tt
JOIN task_type_service_groups g
  ON g.task_type_id = tt.id AND g.code = 'services'
JOIN services s ON s.is_active
WHERE tt.code = 'ordinary'
  AND NOT EXISTS (
      SELECT 1
      FROM task_type_services existing
      WHERE existing.task_type_id = tt.id
        AND existing.group_id = g.id
        AND existing.service_id = s.id
  );
