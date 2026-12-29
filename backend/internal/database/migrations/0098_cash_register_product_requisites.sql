INSERT INTO equipment_type_fields (
    type_id, field_key, label, data_type, required, allow_custom, sort_order, is_active, scope
)
SELECT et.id, f.field_key, f.label, 'text', FALSE, TRUE, f.sort_order, TRUE, 'both'
FROM equipment_types et
CROSS JOIN (
    VALUES
        ('registratsionnyy_nomer', 'Регистрационный номер', 110),
        ('zavodskoy_nomer_fn', 'Заводской номер ФН', 120)
) AS f(field_key, label, sort_order)
WHERE et.code = 'cash_register'
   OR lower(trim(et.name)) IN ('касса', 'кассы')
ON CONFLICT (type_id, field_key) DO NOTHING;

UPDATE equipment_type_fields f
SET scope = 'both'
FROM equipment_types et
WHERE f.type_id = et.id
  AND (et.code = 'cash_register' OR lower(trim(et.name)) IN ('касса', 'кассы'))
  AND f.field_key IN ('registratsionnyy_nomer', 'zavodskoy_nomer_fn');
