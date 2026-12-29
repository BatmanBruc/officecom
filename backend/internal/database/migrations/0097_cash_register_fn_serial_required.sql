UPDATE task_type_fields f
SET required = TRUE
FROM task_types tt
WHERE f.task_type_id = tt.id
  AND tt.code = 'cash_register_registration'
  AND f.field_key = 'zavodskoy_nomer_fn';
