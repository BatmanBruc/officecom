-- Начальная цена позиции и корректировка стоимости инженером.
ALTER TABLE order_items
    ADD COLUMN IF NOT EXISTS initial_unit_price numeric(12,2) NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS price_adjustment_comment text,
    ADD COLUMN IF NOT EXISTS price_adjusted_at timestamptz;

UPDATE order_items
SET initial_unit_price = unit_price
WHERE initial_unit_price = 0;
