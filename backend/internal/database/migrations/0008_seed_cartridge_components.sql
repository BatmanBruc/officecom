-- Демо-картридж и базовый справочник комплектующих.

INSERT INTO cartridges (
    id, barcode, number, manufacturer, vendor, model, volume, created_at, updated_at
) VALUES (
    '00000000-0000-4000-8000-000000000001',
    'TEST-CART-0001',
    '0001',
    'HP',
    'Hewlett-Packard',
    'CF283A',
    '1500 страниц',
    NOW(),
    NOW()
)
ON CONFLICT DO NOTHING;

INSERT INTO components (id, name, price, manufacturer, vendor, created_at, updated_at)
VALUES
    ('00000000-0000-4000-8000-000000000101', 'Чип', 0, NULL, NULL, NOW(), NOW()),
    ('00000000-0000-4000-8000-000000000102', 'Барабан', 0, NULL, NULL, NOW(), NOW()),
    ('00000000-0000-4000-8000-000000000103', 'Фотовал', 0, NULL, NULL, NOW(), NOW()),
    ('00000000-0000-4000-8000-000000000104', 'Ролик заряда', 0, NULL, NULL, NOW(), NOW()),
    ('00000000-0000-4000-8000-000000000105', 'Ракель', 0, NULL, NULL, NOW(), NOW()),
    ('00000000-0000-4000-8000-000000000106', 'Магнитный вал', 0, NULL, NULL, NOW(), NOW()),
    ('00000000-0000-4000-8000-000000000107', 'Дозирующее лезвие', 0, NULL, NULL, NOW(), NOW())
ON CONFLICT DO NOTHING;
