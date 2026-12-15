-- Рабочая структура статусов: заказ и задача живут в одной логике.
--
-- Заказ: new -> formed -> ready -> completed.
-- Задача: created / postponed / returned / in_progress / done / refused.
-- Числовые коды внешней системы больше не являются рабочим статусом заказа:
-- они сохраняются в orders.external_status_code.

ALTER TABLE orders
    ADD COLUMN IF NOT EXISTS external_status_code integer NOT NULL DEFAULT 0;

UPDATE orders
SET external_status_code = CASE status
    WHEN 'new' THEN 1
    WHEN 'ready_for_work' THEN 3
    WHEN 'waiting' THEN 4
    WHEN 'return_to_client' THEN 5
    WHEN 'issued' THEN 6
    WHEN 'ready' THEN 7
    WHEN 'return_from_client' THEN 8
    WHEN 'in_work' THEN 9
    WHEN 'in_progress' THEN 9
    WHEN 'completed' THEN 7
    WHEN 'canceled' THEN 5
    ELSE external_status_code
END
WHERE external_status_code = 0;

ALTER TABLE orders DROP CONSTRAINT IF EXISTS chk_orders_status;
ALTER TABLE orders DROP CONSTRAINT IF EXISTS orders_status_check;

UPDATE orders
SET status = CASE status
    WHEN 'ready_for_work' THEN 'formed'
    WHEN 'waiting' THEN 'formed'
    WHEN 'return_to_client' THEN 'completed'
    WHEN 'issued' THEN 'completed'
    WHEN 'return_from_client' THEN 'formed'
    WHEN 'in_work' THEN 'formed'
    WHEN 'in_progress' THEN 'formed'
    WHEN 'completed' THEN 'ready'
    WHEN 'canceled' THEN 'completed'
    ELSE status
END;

UPDATE order_status_histories
SET status = CASE status
    WHEN 'ready_for_work' THEN 'formed'
    WHEN 'waiting' THEN 'formed'
    WHEN 'return_to_client' THEN 'completed'
    WHEN 'issued' THEN 'completed'
    WHEN 'return_from_client' THEN 'formed'
    WHEN 'in_work' THEN 'formed'
    WHEN 'in_progress' THEN 'formed'
    WHEN 'completed' THEN 'ready'
    WHEN 'canceled' THEN 'completed'
    ELSE status
END;

ALTER TABLE orders
    ADD CONSTRAINT chk_orders_status
    CHECK (status IN ('new', 'formed', 'ready', 'completed'));

ALTER TABLE tasks DROP CONSTRAINT IF EXISTS tasks_status_check;

ALTER TABLE tasks RENAME COLUMN waiting_reason TO postpone_reason;
ALTER TABLE tasks
    ADD COLUMN IF NOT EXISTS return_reason text NOT NULL DEFAULT '';
ALTER TABLE tasks
    ADD COLUMN IF NOT EXISTS refund_amount numeric(12,2) NOT NULL DEFAULT 0;
ALTER TABLE tasks
    ADD COLUMN IF NOT EXISTS refund_final boolean NOT NULL DEFAULT false;

UPDATE tasks
SET status = CASE status
    WHEN 'new' THEN 'created'
    WHEN 'assigned' THEN 'created'
    WHEN 'waiting' THEN 'postponed'
    WHEN 'canceled' THEN 'refused'
    ELSE status
END;

ALTER TABLE tasks ALTER COLUMN status SET DEFAULT 'created';
ALTER TABLE tasks
    ADD CONSTRAINT tasks_status_check
    CHECK (status IN ('created', 'postponed', 'returned', 'in_progress', 'done', 'refused'));

ALTER TABLE task_status_history RENAME COLUMN old_waiting_reason TO old_postpone_reason;
ALTER TABLE task_status_history RENAME COLUMN new_waiting_reason TO new_postpone_reason;
ALTER TABLE task_status_history
    ADD COLUMN IF NOT EXISTS reason text NOT NULL DEFAULT '';

UPDATE task_status_history
SET old_status = CASE old_status
        WHEN 'new' THEN 'created'
        WHEN 'assigned' THEN 'created'
        WHEN 'waiting' THEN 'postponed'
        WHEN 'canceled' THEN 'refused'
        ELSE old_status
    END,
    new_status = CASE new_status
        WHEN 'new' THEN 'created'
        WHEN 'assigned' THEN 'created'
        WHEN 'waiting' THEN 'postponed'
        WHEN 'canceled' THEN 'refused'
        ELSE new_status
    END;
