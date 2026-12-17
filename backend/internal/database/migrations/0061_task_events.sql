-- История событий работы над задачей.
CREATE TABLE IF NOT EXISTS task_events (
    id bigserial PRIMARY KEY,
    task_id uuid NOT NULL REFERENCES tasks (id) ON UPDATE CASCADE ON DELETE CASCADE,
    event_type text NOT NULL DEFAULT '',
    message text NOT NULL DEFAULT '',
    created_by_id uuid REFERENCES users (id) ON UPDATE CASCADE ON DELETE SET NULL,
    created_by_name text NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_task_events_task_created
    ON task_events (task_id, created_at);
