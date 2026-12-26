DELETE FROM task_type_field_options AS o
USING task_type_field_options AS d
WHERE o.field_id = d.field_id
  AND o.value = d.value
  AND o.id <> d.id
  AND o.field_id IN (
      SELECT f.id
      FROM task_type_fields AS f
      JOIN task_types AS tt ON tt.id = f.task_type_id
      WHERE tt.code = 'cash_register_registration'
        AND f.field_key IN ('fn_term', 'ofd_term')
  )
  AND (
      o.sort_order,
      o.created_at,
      o.id
  ) > (
      d.sort_order,
      d.created_at,
      d.id
  );

REINDEX INDEX task_type_field_options_field_id_value_key;
