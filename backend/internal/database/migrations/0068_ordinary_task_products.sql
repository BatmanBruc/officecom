-- Общая задача: можно добавлять товары из каталога (необязательно).
INSERT INTO task_type_products (
    id, task_type_id, product_type_id, quantity, required, sort_order
)
SELECT
    gen_random_uuid(),
    tt.id,
    pt.id,
    1,
    false,
    pt.id
FROM task_types tt
CROSS JOIN product_types pt
WHERE tt.code = 'ordinary'
  AND EXISTS (
      SELECT 1 FROM products p WHERE p.product_type_id = pt.id
  )
ON CONFLICT (task_type_id, product_type_id) DO NOTHING;
