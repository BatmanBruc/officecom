-- Возврат становится отдельной сущностью: причина, товар/задача,
-- окончательность и сумма. Деньги из заказа вычитаются только при final=true.

CREATE TABLE IF NOT EXISTS order_returns (
    id uuid PRIMARY KEY,
    order_id uuid NOT NULL REFERENCES orders (id) ON UPDATE CASCADE ON DELETE CASCADE,
    target_type varchar(20) NOT NULL,
    task_id uuid REFERENCES tasks (id) ON UPDATE CASCADE ON DELETE CASCADE,
    order_product_id uuid REFERENCES order_products (id) ON UPDATE CASCADE ON DELETE CASCADE,
    reason text NOT NULL DEFAULT '',
    final boolean NOT NULL DEFAULT false,
    amount numeric(12,2) NOT NULL DEFAULT 0,
    created_by_id uuid REFERENCES users (id) ON UPDATE CASCADE ON DELETE SET NULL,
    created_at timestamptz NOT NULL DEFAULT NOW(),
    updated_at timestamptz NOT NULL DEFAULT NOW(),
    CONSTRAINT chk_order_returns_target CHECK (
        (target_type = 'task' AND task_id IS NOT NULL AND order_product_id IS NULL) OR
        (target_type = 'product' AND order_product_id IS NOT NULL AND task_id IS NULL)
    )
);

CREATE INDEX IF NOT EXISTS idx_order_returns_order_id ON order_returns (order_id);
CREATE INDEX IF NOT EXISTS idx_order_returns_task_id ON order_returns (task_id);
CREATE INDEX IF NOT EXISTS idx_order_returns_order_product_id ON order_returns (order_product_id);

-- Переносим уже сохранённые данные возврата из задач в новую сущность.
INSERT INTO order_returns (
    id, order_id, target_type, task_id, reason, final, amount, created_at, updated_at
)
SELECT
    gen_random_uuid(),
    t.order_id,
    'task',
    t.id,
    COALESCE(t.return_reason, ''),
    COALESCE(t.refund_final, false),
    COALESCE(t.refund_amount, 0),
    COALESCE(t.updated_at, NOW()),
    COALESCE(t.updated_at, NOW())
FROM tasks t
WHERE COALESCE(t.return_reason, '') <> ''
   OR COALESCE(t.refund_amount, 0) <> 0
   OR COALESCE(t.refund_final, false) = true;

ALTER TABLE tasks DROP COLUMN IF EXISTS return_reason;
ALTER TABLE tasks DROP COLUMN IF EXISTS refund_amount;
ALTER TABLE tasks DROP COLUMN IF EXISTS refund_final;

-- Ранее итог заказа не уменьшался на окончательные возвраты — выравниваем.
UPDATE orders o
SET total_price = GREATEST(
    o.total_price - COALESCE((
        SELECT SUM(r.amount)
        FROM order_returns r
        WHERE r.order_id = o.id AND r.final = true
    ), 0),
    0
);
