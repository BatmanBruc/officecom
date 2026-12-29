INSERT INTO task_type_fields (
    id, task_type_id, field_key, label, data_type, required, sort_order, is_active
)
SELECT gen_random_uuid(), tt.id, 'registratsionnyy_nomer', 'Регистрационный номер',
       'text', FALSE, 110, TRUE
FROM task_types tt
WHERE tt.code = 'cash_register_registration'
ON CONFLICT (task_type_id, field_key) DO NOTHING;
