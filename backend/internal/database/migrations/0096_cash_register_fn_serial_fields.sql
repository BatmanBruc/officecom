INSERT INTO equipment_type_fields (
    type_id, field_key, label, data_type, required, allow_custom, sort_order, is_active, scope
)
SELECT et.id, 'zavodskoy_nomer_fn', 'Заводской номер ФН',
       'text', FALSE, TRUE, 100, TRUE, 'equipment'
FROM equipment_types et
WHERE et.code = 'cash_register'
ON CONFLICT (type_id, field_key) DO NOTHING;

INSERT INTO task_type_fields (
    id, task_type_id, field_key, label, data_type, required, sort_order, is_active
)
SELECT gen_random_uuid(), tt.id, 'zavodskoy_nomer_fn', 'Заводской номер ФН',
       'text', FALSE, 120, TRUE
FROM task_types tt
WHERE tt.code = 'cash_register_registration'
ON CONFLICT (task_type_id, field_key) DO NOTHING;
