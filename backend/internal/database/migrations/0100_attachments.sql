CREATE TABLE IF NOT EXISTS attachments (
    id uuid PRIMARY KEY,
    order_id uuid NULL REFERENCES orders (id) ON DELETE CASCADE,
    task_id uuid NULL REFERENCES tasks (id) ON DELETE CASCADE,
    file_name text NOT NULL,
    content_type text NOT NULL DEFAULT 'application/octet-stream',
    size bigint NOT NULL DEFAULT 0 CHECK (size >= 0),
    data bytea NOT NULL,
    uploaded_by_id uuid NULL REFERENCES users (id) ON DELETE SET NULL,
    uploaded_by_name text NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL DEFAULT NOW(),
    CONSTRAINT attachments_owner_check CHECK ((order_id IS NULL) <> (task_id IS NULL))
);

CREATE INDEX IF NOT EXISTS idx_attachments_order_id
    ON attachments (order_id);
CREATE INDEX IF NOT EXISTS idx_attachments_task_id
    ON attachments (task_id);
CREATE INDEX IF NOT EXISTS idx_attachments_created_at
    ON attachments (created_at);
