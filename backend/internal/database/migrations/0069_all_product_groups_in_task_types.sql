-- Все группы товаров доступны в общих задачах и задачах по картриджам.
-- Пустые группы не показываются в формах, пока в них нет товаров.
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
WHERE tt.code IN ('ordinary', 'cartridge_work')
ON CONFLICT (task_type_id, product_type_id) DO NOTHING;
