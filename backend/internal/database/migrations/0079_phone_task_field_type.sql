UPDATE task_type_fields
SET data_type = 'phone'
WHERE data_type = 'text'
  AND (field_key = 'phone' OR lower(label) = 'телефон');
