-- Вторая взаимозаменяемая услуга для картриджей.
INSERT INTO services (
    id, slug, name, description, base_price, currency, options,
    is_active, sort_order, without_price, created_at, updated_at
)
SELECT
    gen_random_uuid(), 'cartridge-refill', 'Заправка картриджа',
    'Заправка картриджа клиента', 500.00, 'RUB', '[]'::jsonb,
    true, 10, false, NOW(), NOW()
WHERE NOT EXISTS (SELECT 1 FROM services WHERE slug = 'cartridge-refill');
