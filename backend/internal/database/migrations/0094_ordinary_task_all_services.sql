-- «Общая» задача должна позволять выбирать любую активную услугу каталога.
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
