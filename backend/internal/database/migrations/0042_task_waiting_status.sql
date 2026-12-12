-- Статус ожидания и причина ожидания задачи.
ALTER TABLE tasks
    ADD COLUMN IF NOT EXISTS waiting_reason text NOT NULL DEFAULT '';

ALTER TABLE tasks
    DROP CONSTRAINT IF EXISTS tasks_status_check;

ALTER TABLE tasks
    ADD CONSTRAINT tasks_status_check
    CHECK (status IN ('new', 'assigned', 'in_progress', 'waiting', 'done', 'canceled'));
