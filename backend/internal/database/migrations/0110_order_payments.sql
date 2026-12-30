ALTER TABLE orders
    DROP CONSTRAINT IF EXISTS chk_orders_payment_status;

ALTER TABLE orders
    ADD CONSTRAINT chk_orders_payment_status
    CHECK (
        payment_status IN (
            'unpaid',
            'partially_paid',
            'paid',
            'partial_refunded',
            'refunded'
        )
    );

CREATE TABLE IF NOT EXISTS order_payment_operations (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    order_id uuid NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    kind varchar(20) NOT NULL CHECK (kind IN ('payment', 'refund')),
    amount numeric(12,2) NOT NULL CHECK (amount > 0),
    method varchar(20) NOT NULL DEFAULT 'cash',
    comment text NOT NULL DEFAULT '',
    created_by_id uuid REFERENCES users(id) ON DELETE SET NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_order_payment_operations_order_id
    ON order_payment_operations (order_id);

CREATE INDEX IF NOT EXISTS idx_order_payment_operations_kind
    ON order_payment_operations (kind);

INSERT INTO order_payment_operations (
    id,
    order_id,
    kind,
    amount,
    method,
    comment,
    created_by_id,
    created_at
)
SELECT
    gen_random_uuid(),
    o.id,
    'payment',
    o.paid_amount,
    'cash',
    'Оплата до введения журнала платежей',
    o.manager_id,
    COALESCE(o.paid_at, o.created_at)
FROM orders o
WHERE o.paid_amount > 0
  AND NOT EXISTS (
      SELECT 1
      FROM order_payment_operations opo
      WHERE opo.order_id = o.id
  );
