-- История изменения статуса задачи.
CREATE TABLE IF NOT EXISTS task_status_history (
    id uuid PRIMARY KEY,
    task_id uuid NOT NULL REFERENCES tasks (id) ON UPDATE CASCADE ON DELETE CASCADE,
    old_status text NOT NULL DEFAULT '',
    new_status text NOT NULL DEFAULT '',
    old_waiting_reason text NOT NULL DEFAULT '',
    new_waiting_reason text NOT NULL DEFAULT '',
    changed_by uuid REFERENCES users (id) ON UPDATE CASCADE ON DELETE SET NULL,
    changed_by_name text NOT NULL DEFAULT '',
    changed_at timestamptz NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_task_status_history_task
    ON task_status_history (task_id, changed_at DESC);
