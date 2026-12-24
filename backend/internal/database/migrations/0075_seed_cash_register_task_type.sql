INSERT INTO task_types (id, code, name, description, is_active)
VALUES (
    '33333333-3333-4333-8333-333333333333',
    'cash_register_registration',
    'Регистрация кассы',
    '',
    TRUE
)
ON CONFLICT (code) DO NOTHING;

INSERT INTO task_type_fields (
    id, task_type_id, field_key, label, data_type, required, sort_order, is_active
)
SELECT gen_random_uuid(), tt.id, f.field_key, f.label, f.data_type, f.required, f.sort_order, TRUE
FROM task_types tt
CROSS JOIN (
    VALUES
        ('phone', 'Телефон', 'text', TRUE, 0),
        ('organization', 'Организация', 'text', TRUE, 10),
        ('address', 'Адрес установки', 'text', TRUE, 20),
        ('place', 'Место установки', 'text', TRUE, 30),
        ('model', 'Модель кассы', 'select', TRUE, 40),
        ('fn_term', 'Срок ФН', 'select', TRUE, 50),
        ('ofd_term', 'Срок ОФД', 'select', TRUE, 60),
        ('taxation', 'Налогообложение', 'select', TRUE, 70),
        ('excise', 'Акцизные товары', 'bool', FALSE, 80),
        ('marked', 'Маркированные товары', 'bool', FALSE, 90),
        ('ffd', 'ФФД', 'select', TRUE, 100)
) AS f(field_key, label, data_type, required, sort_order)
WHERE tt.code = 'cash_register_registration'
ON CONFLICT (task_type_id, field_key) DO NOTHING;

INSERT INTO task_type_field_options (
    id, field_id, value, label, sort_order, is_active
)
SELECT gen_random_uuid(), f.id, o.value, o.label, o.sort_order, TRUE
FROM task_type_fields f
JOIN task_types tt ON tt.id = f.task_type_id
JOIN (
    VALUES
        ('model', 'АТОЛ 30Ф', 'АТОЛ 30Ф', 0),
        ('model', 'АТОЛ 91Ф', 'АТОЛ 91Ф', 10),
        ('model', 'Эвотор 5', 'Эвотор 5', 20),
        ('model', 'Эвотор 7.3', 'Эвотор 7.3', 30),
        ('model', 'Штрих-М-01Ф', 'Штрих-М-01Ф', 40),
        ('model', 'Меркурий-115Ф', 'Меркурий-115Ф', 50),
        ('model', 'Другая', 'Другая', 60),
        ('fn_term', '13 месяцев', '13 месяцев', 0),
        ('fn_term', '15 месяцев', '15 месяцев', 10),
        ('fn_term', '36 месяцев', '36 месяцев', 20),
        ('ofd_term', '3 месяца', '3 месяца', 0),
        ('ofd_term', '6 месяцев', '6 месяцев', 10),
        ('ofd_term', '12 месяцев', '12 месяцев', 20),
        ('ofd_term', '15 месяцев', '15 месяцев', 30),
        ('ofd_term', '36 месяцев', '36 месяцев', 40),
        ('taxation', 'ОСН', 'ОСН', 0),
        ('taxation', 'УСН «Доходы»', 'УСН «Доходы»', 10),
        ('taxation', 'УСН «Доходы минус расходы»', 'УСН «Доходы минус расходы»', 20),
        ('taxation', 'Патент', 'Патент', 30),
        ('taxation', 'ЕСХН', 'ЕСХН', 40),
        ('taxation', 'НПД', 'НПД', 50),
        ('ffd', '1.05', '1.05', 0),
        ('ffd', '1.1', '1.1', 10),
        ('ffd', '1.2', '1.2', 20)
) AS o(field_key, value, label, sort_order)
    ON f.field_key = o.field_key
WHERE tt.code = 'cash_register_registration'
ON CONFLICT (field_id, value) DO NOTHING;
