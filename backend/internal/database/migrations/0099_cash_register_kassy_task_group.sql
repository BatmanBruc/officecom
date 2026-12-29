INSERT INTO task_type_products (
    id, task_type_id, product_type_id, quantity, required, sort_order
)
SELECT gen_random_uuid(), tt.id, et.id, 1, FALSE, et.id
FROM task_types tt
CROSS JOIN equipment_types et
WHERE tt.code = 'cash_register_registration'
  AND (et.code = 'cash_register' OR lower(trim(et.name)) IN ('касса', 'кассы'))
ON CONFLICT (task_type_id, product_type_id) DO NOTHING;
