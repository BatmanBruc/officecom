-- Пауза таймера работы при переводе задачи в «Отложен».
ALTER TABLE tasks
    ADD COLUMN IF NOT EXISTS work_stopped_at timestamptz,
    ADD COLUMN IF NOT EXISTS work_paused_seconds integer NOT NULL DEFAULT 0;

-- Для уже отложенных задач фиксируем момент остановки по истории статусов.
UPDATE tasks t
SET work_stopped_at = h.changed_at
FROM (
    SELECT DISTINCT ON (task_id) task_id, changed_at
    FROM task_status_history
    WHERE new_status = 'postponed'
    ORDER BY task_id, changed_at DESC
) h
WHERE t.id = h.task_id
  AND t.status = 'postponed'
  AND t.work_started_at IS NOT NULL
  AND t.work_stopped_at IS NULL;

UPDATE tasks
SET refill_finished_at = work_stopped_at
WHERE status = 'postponed'
  AND work_stopped_at IS NOT NULL
  AND refill_started_at IS NOT NULL
  AND refill_finished_at IS NULL;
