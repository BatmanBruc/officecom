-- Товар: тонер.

INSERT INTO products (id, barcode, name, price, manufacturer, vendor, created_at, updated_at)
VALUES (
    '00000000-0000-4000-8000-000000000108',
    '2000000001081',
    'Тонер',
    80000,
    NULL,
    NULL,
    NOW(),
    NOW()
)
ON CONFLICT DO NOTHING;
