-- Группы товаров.
CREATE TABLE IF NOT EXISTS product_types (
    id bigserial PRIMARY KEY,
    code text NOT NULL UNIQUE,
    name text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT NOW()
);

ALTER TABLE products
    ADD COLUMN IF NOT EXISTS product_type_id bigint;

ALTER TABLE products
    DROP CONSTRAINT IF EXISTS fk_products_product_type;

ALTER TABLE products
    ADD CONSTRAINT fk_products_product_type
    FOREIGN KEY (product_type_id) REFERENCES product_types (id)
    ON UPDATE CASCADE ON DELETE SET NULL;

CREATE INDEX IF NOT EXISTS idx_products_product_type
    ON products (product_type_id);

INSERT INTO product_types (code, name)
VALUES
    ('cartridge', 'Картриджи'),
    ('chip', 'Чипы'),
    ('toner', 'Тонеры'),
    ('drum', 'Барабаны'),
    ('photoreceptor', 'Фотовалы'),
    ('roller', 'Ролики'),
    ('blade', 'Ракели'),
    ('other', 'Прочее')
ON CONFLICT (code) DO NOTHING;

UPDATE products SET product_type_id = (SELECT id FROM product_types WHERE code = 'chip')
WHERE product_type_id IS NULL AND name ILIKE '%чип%';
UPDATE products SET product_type_id = (SELECT id FROM product_types WHERE code = 'drum')
WHERE product_type_id IS NULL AND name ILIKE '%барабан%';
UPDATE products SET product_type_id = (SELECT id FROM product_types WHERE code = 'photoreceptor')
WHERE product_type_id IS NULL AND name ILIKE '%фотовал%';
UPDATE products SET product_type_id = (SELECT id FROM product_types WHERE code = 'roller')
WHERE product_type_id IS NULL AND name ILIKE '%ролик%';
UPDATE products SET product_type_id = (SELECT id FROM product_types WHERE code = 'blade')
WHERE product_type_id IS NULL AND name ILIKE '%рак%';
UPDATE products SET product_type_id = (SELECT id FROM product_types WHERE code = 'other')
WHERE product_type_id IS NULL;

-- Типы задач.
CREATE TABLE IF NOT EXISTS task_types (
    id uuid PRIMARY KEY,
    code text NOT NULL UNIQUE,
    name text NOT NULL,
    description text NOT NULL DEFAULT '',
    is_active boolean NOT NULL DEFAULT TRUE,
    created_at timestamptz NOT NULL DEFAULT NOW(),
    updated_at timestamptz NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS task_type_equipment (
    id uuid PRIMARY KEY,
    task_type_id uuid NOT NULL REFERENCES task_types (id) ON UPDATE CASCADE ON DELETE CASCADE,
    equipment_type_id bigint NOT NULL REFERENCES equipment_types (id) ON UPDATE CASCADE ON DELETE RESTRICT,
    min_quantity integer NOT NULL DEFAULT 1 CHECK (min_quantity >= 0),
    max_quantity integer NOT NULL DEFAULT 1 CHECK (max_quantity >= 1),
    sort_order integer NOT NULL DEFAULT 0,
    UNIQUE (task_type_id, equipment_type_id)
);

CREATE TABLE IF NOT EXISTS task_type_service_groups (
    id uuid PRIMARY KEY,
    task_type_id uuid NOT NULL REFERENCES task_types (id) ON UPDATE CASCADE ON DELETE CASCADE,
    code text NOT NULL,
    name text NOT NULL,
    min_select integer NOT NULL DEFAULT 1 CHECK (min_select >= 0),
    max_select integer NOT NULL DEFAULT 1 CHECK (max_select >= 1),
    sort_order integer NOT NULL DEFAULT 0,
    UNIQUE (task_type_id, code)
);

CREATE TABLE IF NOT EXISTS task_type_services (
    id uuid PRIMARY KEY,
    task_type_id uuid NOT NULL REFERENCES task_types (id) ON UPDATE CASCADE ON DELETE CASCADE,
    group_id uuid REFERENCES task_type_service_groups (id) ON UPDATE CASCADE ON DELETE CASCADE,
    service_id uuid NOT NULL REFERENCES services (id) ON UPDATE CASCADE ON DELETE RESTRICT,
    quantity integer NOT NULL DEFAULT 1 CHECK (quantity > 0),
    is_default boolean NOT NULL DEFAULT FALSE,
    sort_order integer NOT NULL DEFAULT 0
);

CREATE INDEX IF NOT EXISTS idx_task_type_services_type
    ON task_type_services (task_type_id);

CREATE TABLE IF NOT EXISTS task_type_products (
    id uuid PRIMARY KEY,
    task_type_id uuid NOT NULL REFERENCES task_types (id) ON UPDATE CASCADE ON DELETE CASCADE,
    product_type_id bigint NOT NULL REFERENCES product_types (id) ON UPDATE CASCADE ON DELETE RESTRICT,
    quantity integer NOT NULL DEFAULT 1 CHECK (quantity > 0),
    required boolean NOT NULL DEFAULT TRUE,
    sort_order integer NOT NULL DEFAULT 0,
    UNIQUE (task_type_id, product_type_id)
);

-- Тип задачи в задаче.
ALTER TABLE tasks
    ADD COLUMN IF NOT EXISTS task_type_id uuid,
    ADD COLUMN IF NOT EXISTS task_type_name text NOT NULL DEFAULT '';

ALTER TABLE tasks
    DROP CONSTRAINT IF EXISTS fk_tasks_task_type;

ALTER TABLE tasks
    ADD CONSTRAINT fk_tasks_task_type
    FOREIGN KEY (task_type_id) REFERENCES task_types (id)
    ON UPDATE CASCADE ON DELETE SET NULL;

CREATE INDEX IF NOT EXISTS idx_tasks_task_type ON tasks (task_type_id);

-- Снимки строк шаблона.
ALTER TABLE task_services
    ADD COLUMN IF NOT EXISTS task_type_service_id uuid,
    ADD COLUMN IF NOT EXISTS service_group_id uuid,
    ADD COLUMN IF NOT EXISTS service_group_code text NOT NULL DEFAULT '';

ALTER TABLE task_products
    ADD COLUMN IF NOT EXISTS task_type_product_id uuid,
    ADD COLUMN IF NOT EXISTS product_type_id bigint;

-- История замены услуги в задаче.
CREATE TABLE IF NOT EXISTS task_service_history (
    id uuid PRIMARY KEY,
    task_id uuid NOT NULL REFERENCES tasks (id) ON UPDATE CASCADE ON DELETE CASCADE,
    old_service_id uuid,
    old_service_name text NOT NULL DEFAULT '',
    old_unit_price numeric(12,2) NOT NULL DEFAULT 0,
    new_service_id uuid,
    new_service_name text NOT NULL DEFAULT '',
    new_unit_price numeric(12,2) NOT NULL DEFAULT 0,
    changed_by uuid REFERENCES users (id) ON UPDATE CASCADE ON DELETE SET NULL,
    changed_by_name text NOT NULL DEFAULT '',
    changed_at timestamptz NOT NULL DEFAULT NOW(),
    reason text NOT NULL DEFAULT ''
);

CREATE INDEX IF NOT EXISTS idx_task_service_history_task
    ON task_service_history (task_id, changed_at DESC);
