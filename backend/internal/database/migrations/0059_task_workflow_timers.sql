-- Таймеры процесса работы над задачей.
ALTER TABLE tasks
    ADD COLUMN IF NOT EXISTS work_started_at timestamptz,
    ADD COLUMN IF NOT EXISTS refill_started_at timestamptz,
    ADD COLUMN IF NOT EXISTS refill_finished_at timestamptz;

UPDATE tasks
SET work_started_at = updated_at
WHERE status = 'in_progress'
  AND work_started_at IS NULL;
