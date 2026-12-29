-- Ранее услуги, добавленные в тип задачи через интерфейс, были автоматическими.
-- Переносим их в группу вариантов выбора.
INSERT INTO task_type_service_groups (
    id, task_type_id, code, name, min_select, max_select, sort_order
)
SELECT gen_random_uuid(), tts.task_type_id, 'services', 'Услуги', 0, 100, 0
FROM task_type_services tts
WHERE tts.group_id IS NULL
  AND NOT EXISTS (
      SELECT 1
      FROM task_type_service_groups g
      WHERE g.task_type_id = tts.task_type_id
  )
GROUP BY tts.task_type_id
ON CONFLICT (task_type_id, code) DO NOTHING;

WITH targets AS (
    SELECT
        tts.task_type_id,
        COALESCE(
            (
                SELECT g.id
                FROM task_type_service_groups g
                WHERE g.task_type_id = tts.task_type_id
                  AND g.code = 'services'
                ORDER BY g.sort_order
                LIMIT 1
            ),
            (
                SELECT g.id
                FROM task_type_service_groups g
                WHERE g.task_type_id = tts.task_type_id
                ORDER BY g.sort_order, g.id
                LIMIT 1
            )
        ) AS group_id
    FROM task_type_services tts
    WHERE tts.group_id IS NULL
)
DELETE FROM task_type_services tts
USING targets
WHERE tts.task_type_id = targets.task_type_id
  AND tts.group_id IS NULL
  AND targets.group_id IS NOT NULL
  AND EXISTS (
      SELECT 1
      FROM task_type_services existing
      WHERE existing.task_type_id = tts.task_type_id
        AND existing.group_id = targets.group_id
        AND existing.service_id = tts.service_id
  );

WITH targets AS (
    SELECT
        tts.task_type_id,
        COALESCE(
            (
                SELECT g.id
                FROM task_type_service_groups g
                WHERE g.task_type_id = tts.task_type_id
                  AND g.code = 'services'
                ORDER BY g.sort_order
                LIMIT 1
            ),
            (
                SELECT g.id
                FROM task_type_service_groups g
                WHERE g.task_type_id = tts.task_type_id
                ORDER BY g.sort_order, g.id
                LIMIT 1
            )
        ) AS group_id
    FROM task_type_services tts
    WHERE tts.group_id IS NULL
)
UPDATE task_type_services tts
SET group_id = targets.group_id
FROM targets
WHERE tts.task_type_id = targets.task_type_id
  AND tts.group_id IS NULL
  AND targets.group_id IS NOT NULL;
