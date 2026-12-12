-- В шаблон «Работа с картриджем» добавляем все группы товаров.
-- Количество — 1, товары необязательные.
INSERT INTO task_type_products (
    id, task_type_id, product_type_id, quantity, required, sort_order
)
SELECT
    gen_random_uuid(),
    '11111111-1111-4111-8111-111111111111',
    pt.id,
    1,
    FALSE,
    pt.id
FROM product_types pt
ON CONFLICT (task_type_id, product_type_id) DO NOTHING;
