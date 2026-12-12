-- Уточняем группы для лезвий и валов.
INSERT INTO product_types (code, name)
VALUES
    ('doctor_blade', 'Дозирующие лезвия'),
    ('magnetic_shaft', 'Магнитные валы')
ON CONFLICT (code) DO NOTHING;

UPDATE products
SET product_type_id = (SELECT id FROM product_types WHERE code = 'doctor_blade')
WHERE name ILIKE '%дозирующ%'
   OR name ILIKE '%дозирующее лезвие%';

UPDATE products
SET product_type_id = (SELECT id FROM product_types WHERE code = 'magnetic_shaft')
WHERE name ILIKE '%магнитн%вал%';
