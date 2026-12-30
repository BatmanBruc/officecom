ALTER TABLE order_products
    ADD COLUMN IF NOT EXISTS equipment_issued_at timestamptz;

-- Ранее оборудование для купленных картриджей и проданных единиц
-- оборудования создавалось автоматически при подтверждении оплаты.
UPDATE order_products op
SET equipment_issued_at = o.paid_at
FROM orders o
WHERE op.order_id = o.id
  AND o.paid_at IS NOT NULL
  AND op.equipment_id IS NOT NULL;

UPDATE order_products op
SET equipment_issued_at = o.paid_at
FROM orders o, products p, equipment_types et
WHERE op.order_id = o.id
  AND p.id = op.product_id
  AND et.id = p.product_type_id
  AND o.paid_at IS NOT NULL
  AND op.product_id IS NOT NULL
  AND et.code = 'cartridge';
