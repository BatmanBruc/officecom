INSERT INTO equipment_types (code, name, description)
SELECT 'cash_register', 'Касса', ''
WHERE NOT EXISTS (
    SELECT 1 FROM equipment_types
    WHERE code = 'cash_register' OR lower(name) = 'касса'
)
ON CONFLICT (code) DO NOTHING;

INSERT INTO task_type_products (
    id, task_type_id, product_type_id, quantity, required, sort_order
)
SELECT gen_random_uuid(), tt.id, et.id, 1, FALSE, et.id
FROM task_types tt
JOIN equipment_types et ON et.code = 'cash_register'
ON CONFLICT (task_type_id, product_type_id) DO NOTHING;
