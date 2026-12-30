-- Расчёт по длине/количеству перенесён в количество услуги задачи.
-- Удаляем только опции нового типа quantity; остальные опции не трогаем.
UPDATE services
SET base_price = (options->0->>'price_per_unit')::numeric
WHERE jsonb_typeof(options) = 'array'
  AND jsonb_array_length(options) = 1
  AND options->0->>'type' = 'quantity'
  AND base_price = 0
  AND COALESCE((options->0->>'price_per_unit')::numeric, 0) > 0;

UPDATE services
SET options = '[]'::jsonb
WHERE jsonb_typeof(options) = 'array'
  AND jsonb_array_length(options) > 0
  AND NOT EXISTS (
      SELECT 1
      FROM jsonb_array_elements(options) AS item
      WHERE item->>'type' <> 'quantity'
  );
