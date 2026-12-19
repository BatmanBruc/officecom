-- Объединение групп товаров с типами оборудования.
-- После миграции типы товаров и оборудования хранятся в equipment_types.
ALTER TABLE products
    ADD COLUMN IF NOT EXISTS attributes jsonb NOT NULL DEFAULT '{}'::jsonb;

-- Группы товаров, которых ещё нет среди типов оборудования.
INSERT INTO equipment_types (code, name, description)
SELECT pt.code, pt.name, ''
FROM product_types pt
WHERE NOT EXISTS (
    SELECT 1 FROM equipment_types et WHERE et.code = pt.code
);

ALTER TABLE products
    DROP CONSTRAINT IF EXISTS fk_products_product_type;
ALTER TABLE task_type_products
    DROP CONSTRAINT IF EXISTS task_type_products_product_type_id_fkey;

-- Переводим ссылки товаров и групп типов задач на единый справочник.
UPDATE products p
SET product_type_id = et.id
FROM product_types pt
JOIN equipment_types et ON et.code = pt.code
WHERE p.product_type_id = pt.id;

CREATE TEMP TABLE _unified_task_type_products AS
SELECT
    ttp.id,
    ttp.task_type_id,
    et.id AS product_type_id,
    ttp.quantity,
    ttp.required,
    ttp.sort_order
FROM task_type_products ttp
JOIN product_types pt ON pt.id = ttp.product_type_id
JOIN equipment_types et ON et.code = pt.code;

DELETE FROM task_type_products;

INSERT INTO task_type_products (
    id, task_type_id, product_type_id, quantity, required, sort_order
)
SELECT id, task_type_id, product_type_id, quantity, required, sort_order
FROM _unified_task_type_products;

DROP TABLE _unified_task_type_products;

-- Все единые типы доступны как группы товаров в шаблонах задач.
INSERT INTO task_type_products (
    id, task_type_id, product_type_id, quantity, required, sort_order
)
SELECT gen_random_uuid(), tt.id, et.id, 1, false, et.id
FROM task_types tt
CROSS JOIN equipment_types et
ON CONFLICT (task_type_id, product_type_id) DO NOTHING;

ALTER TABLE products
    ADD CONSTRAINT fk_products_product_type
    FOREIGN KEY (product_type_id) REFERENCES equipment_types (id)
    ON UPDATE CASCADE ON DELETE SET NULL;
ALTER TABLE task_type_products
    ADD CONSTRAINT task_type_products_product_type_id_fkey
    FOREIGN KEY (product_type_id) REFERENCES equipment_types (id)
    ON UPDATE CASCADE ON DELETE RESTRICT;

DROP TABLE product_types;
