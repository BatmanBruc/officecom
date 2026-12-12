-- Пример типа задачи: работа с одним картриджем.
INSERT INTO task_types (id, code, name, description)
VALUES (
    '11111111-1111-4111-8111-111111111111',
    'cartridge_work',
    'Работа с картриджем',
    'Один картридж, обслуживание или заправка'
)
ON CONFLICT (code) DO NOTHING;

INSERT INTO task_type_equipment (
    id, task_type_id, equipment_type_id, min_quantity, max_quantity, sort_order
)
SELECT
    '11111111-1111-4111-8111-111111111112',
    '11111111-1111-4111-8111-111111111111',
    et.id,
    1,
    1,
    0
FROM equipment_types et
WHERE et.code = 'cartridge'
ON CONFLICT (task_type_id, equipment_type_id) DO NOTHING;

INSERT INTO task_type_service_groups (
    id, task_type_id, code, name, min_select, max_select, sort_order
)
VALUES (
    '11111111-1111-4111-8111-111111111113',
    '11111111-1111-4111-8111-111111111111',
    'cartridge_work',
    'Что делаем с картриджем',
    1,
    1,
    0
)
ON CONFLICT (task_type_id, code) DO NOTHING;

INSERT INTO task_type_services (
    id, task_type_id, group_id, service_id, quantity, is_default, sort_order
)
SELECT
    '11111111-1111-4111-8111-111111111114',
    '11111111-1111-4111-8111-111111111111',
    '11111111-1111-4111-8111-111111111113',
    s.id,
    1,
    TRUE,
    0
FROM services s
WHERE s.slug = 'cartridge-maintenance'
ON CONFLICT DO NOTHING;

INSERT INTO task_type_services (
    id, task_type_id, group_id, service_id, quantity, is_default, sort_order
)
SELECT
    '11111111-1111-4111-8111-111111111115',
    '11111111-1111-4111-8111-111111111111',
    '11111111-1111-4111-8111-111111111113',
    s.id,
    1,
    FALSE,
    1
FROM services s
WHERE s.slug = 'cartridge-refill'
ON CONFLICT DO NOTHING;
