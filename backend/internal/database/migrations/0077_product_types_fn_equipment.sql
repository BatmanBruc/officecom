INSERT INTO equipment_types (code, name, description)
SELECT 'fn', 'ФН', ''
WHERE NOT EXISTS (
    SELECT 1 FROM equipment_types
    WHERE code = 'fn' OR lower(name) = 'фн'
)
ON CONFLICT (code) DO NOTHING;

INSERT INTO equipment_types (code, name, description)
SELECT 'equipment', 'Оборудование', ''
WHERE NOT EXISTS (
    SELECT 1 FROM equipment_types
    WHERE code = 'equipment' OR lower(name) = 'оборудование'
)
ON CONFLICT (code) DO NOTHING;

INSERT INTO task_type_products (
    id, task_type_id, product_type_id, quantity, required, sort_order
)
SELECT gen_random_uuid(), tt.id, et.id, 1, FALSE, et.id
FROM task_types tt
JOIN equipment_types et ON et.code IN ('fn', 'equipment')
ON CONFLICT (task_type_id, product_type_id) DO NOTHING;
