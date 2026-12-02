-- Действия обслуживания: справочник и массив ID в обслуживании.

CREATE TABLE IF NOT EXISTS actions (
    id uuid NOT NULL,
    name varchar(200) NOT NULL,
    barcode varchar(13) NOT NULL,
    price bigint NOT NULL DEFAULT 0,
    created_at timestamptz,
    updated_at timestamptz,
    CONSTRAINT actions_pkey PRIMARY KEY (id),
    CONSTRAINT chk_actions_barcode_ean13 CHECK (barcode ~ '^21[0-9]{11}$')
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_actions_barcode ON actions (barcode);
CREATE INDEX IF NOT EXISTS idx_actions_name ON actions (name);

ALTER TABLE cartridge_maintenances
    ALTER COLUMN actions TYPE jsonb
    USING CASE
        WHEN actions IS NULL OR btrim(actions) = '' THEN '[]'::jsonb
        WHEN actions LIKE '[%' THEN actions::jsonb
        ELSE '[]'::jsonb
    END;

ALTER TABLE cartridge_maintenances
    ALTER COLUMN actions SET DEFAULT '[]'::jsonb;

ALTER TABLE cartridge_maintenances
    ALTER COLUMN actions SET NOT NULL;

INSERT INTO actions (id, name, barcode, price, created_at, updated_at)
VALUES
    ('00000000-0000-4000-8000-000000000201', 'Диагностика', '2100000001019', 30000, NOW(), NOW()),
    ('00000000-0000-4000-8000-000000000202', 'Чистка', '2100000001026', 50000, NOW(), NOW()),
    ('00000000-0000-4000-8000-000000000203', 'Заправка', '2100000001033', 70000, NOW(), NOW()),
    ('00000000-0000-4000-8000-000000000204', 'Замена чипа', '2100000001040', 60000, NOW(), NOW()),
    ('00000000-0000-4000-8000-000000000205', 'Замена барабана', '2100000001057', 130000, NOW(), NOW()),
    ('00000000-0000-4000-8000-000000000206', 'Замена фотовала', '2100000001064', 100000, NOW(), NOW()),
    ('00000000-0000-4000-8000-000000000207', 'Замена ролика заряда', '2100000001071', 50000, NOW(), NOW()),
    ('00000000-0000-4000-8000-000000000208', 'Замена ракеля', '2100000001088', 45000, NOW(), NOW()),
    ('00000000-0000-4000-8000-000000000209', 'Замена магнитного вала', '2100000001095', 80000, NOW(), NOW()),
    ('00000000-0000-4000-8000-000000000210', 'Замена дозирующего лезвия', '2100000001101', 55000, NOW(), NOW())
ON CONFLICT DO NOTHING;
