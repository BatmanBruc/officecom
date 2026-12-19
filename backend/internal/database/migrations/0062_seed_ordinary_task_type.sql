-- Обычная задача: без оборудования, услуг и товаров; описание и смена статуса.
INSERT INTO task_types (id, code, name, description)
VALUES (
    '22222222-2222-4222-8222-222222222222',
    'ordinary',
    'Обычная',
    'Задача с описанием и сменой статуса'
)
ON CONFLICT (code) DO NOTHING;
