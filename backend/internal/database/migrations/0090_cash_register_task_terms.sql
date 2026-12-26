DELETE FROM task_type_field_options AS o
USING task_type_fields AS f
JOIN task_types AS tt ON tt.id = f.task_type_id
WHERE o.field_id = f.id
  AND tt.code = 'cash_register_registration'
  AND f.field_key IN ('fn_term', 'ofd_term')
  AND o.value NOT IN ('15 месяцев', '36 месяцев');

INSERT INTO task_type_field_options (
    id, field_id, value, label, sort_order, is_active
)
SELECT gen_random_uuid(), f.id, v.value, v.label, v.sort_order, TRUE
FROM task_type_fields AS f
JOIN task_types AS tt ON tt.id = f.task_type_id
CROSS JOIN (
    VALUES
        ('15 месяцев', '15 месяцев', 10),
        ('36 месяцев', '36 месяцев', 20)
) AS v(value, label, sort_order)
WHERE tt.code = 'cash_register_registration'
  AND f.field_key IN ('fn_term', 'ofd_term')
ON CONFLICT (field_id, value) DO UPDATE
SET label = EXCLUDED.label,
    sort_order = EXCLUDED.sort_order,
    is_active = TRUE;
