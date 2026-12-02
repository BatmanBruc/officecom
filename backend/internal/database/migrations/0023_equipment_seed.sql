-- Начальные типы оборудования и пример схемы полей.

INSERT INTO equipment_types (code, name, description)
VALUES
    ('printer', 'Принтер', 'Лазерный или струйный принтер'),
    ('mfu', 'МФУ', 'Многофункциональное устройство'),
    ('laptop', 'Ноутбук', 'Портативный компьютер')
ON CONFLICT (code) DO NOTHING;

INSERT INTO equipment_type_fields (type_id, field_key, label, data_type, sort_order)
SELECT id, 'manufacturer', 'Производитель', 'text', 10
FROM equipment_types WHERE code = 'printer'
ON CONFLICT (type_id, field_key) DO NOTHING;

INSERT INTO equipment_type_fields (type_id, field_key, label, data_type, sort_order)
SELECT id, 'model', 'Модель', 'text', 20
FROM equipment_types WHERE code = 'printer'
ON CONFLICT (type_id, field_key) DO NOTHING;

INSERT INTO equipment_type_fields (type_id, field_key, label, data_type, sort_order)
SELECT id, 'serial', 'Серийный номер', 'text', 30
FROM equipment_types WHERE code = 'printer'
ON CONFLICT (type_id, field_key) DO NOTHING;

INSERT INTO equipment_type_fields (type_id, field_key, label, data_type, sort_order)
SELECT id, 'manufacturer', 'Производитель', 'text', 10
FROM equipment_types WHERE code = 'mfu'
ON CONFLICT (type_id, field_key) DO NOTHING;

INSERT INTO equipment_type_fields (type_id, field_key, label, data_type, sort_order)
SELECT id, 'model', 'Модель', 'text', 20
FROM equipment_types WHERE code = 'mfu'
ON CONFLICT (type_id, field_key) DO NOTHING;

INSERT INTO equipment_type_fields (type_id, field_key, label, data_type, sort_order)
SELECT id, 'manufacturer', 'Производитель', 'text', 10
FROM equipment_types WHERE code = 'laptop'
ON CONFLICT (type_id, field_key) DO NOTHING;

INSERT INTO equipment_type_fields (type_id, field_key, label, data_type, sort_order)
SELECT id, 'model', 'Модель', 'text', 20
FROM equipment_types WHERE code = 'laptop'
ON CONFLICT (type_id, field_key) DO NOTHING;

INSERT INTO equipment_type_fields (type_id, field_key, label, data_type, sort_order)
SELECT id, 'cpu', 'Процессор', 'text', 30
FROM equipment_types WHERE code = 'laptop'
ON CONFLICT (type_id, field_key) DO NOTHING;

INSERT INTO equipment_type_fields (type_id, field_key, label, data_type, sort_order)
SELECT id, 'ram', 'ОЗУ, ГБ', 'int', 40
FROM equipment_types WHERE code = 'laptop'
ON CONFLICT (type_id, field_key) DO NOTHING;

-- Варианты производителя для принтеров.
INSERT INTO equipment_field_options (field_id, value, label, sort_order)
SELECT f.id, 'epson', 'Epson', 10
FROM equipment_type_fields f
JOIN equipment_types t ON t.id = f.type_id
WHERE t.code = 'printer' AND f.field_key = 'manufacturer'
ON CONFLICT (field_id, parent_id, value) DO NOTHING;

INSERT INTO equipment_field_options (field_id, value, label, sort_order)
SELECT f.id, 'canon', 'Canon', 20
FROM equipment_type_fields f
JOIN equipment_types t ON t.id = f.type_id
WHERE t.code = 'printer' AND f.field_key = 'manufacturer'
ON CONFLICT (field_id, parent_id, value) DO NOTHING;

-- Модели, зависимые от производителя.
INSERT INTO equipment_field_options (field_id, parent_id, value, label, sort_order)
SELECT model_field.id, parent_option.id, 'l1330', 'L1330', 10
FROM equipment_type_fields model_field
JOIN equipment_types t ON t.id = model_field.type_id
JOIN equipment_type_fields manufacturer_field
  ON manufacturer_field.type_id = t.id AND manufacturer_field.field_key = 'manufacturer'
JOIN equipment_field_options parent_option
  ON parent_option.field_id = manufacturer_field.id AND parent_option.value = 'epson'
WHERE t.code = 'printer' AND model_field.field_key = 'model'
ON CONFLICT (field_id, parent_id, value) DO NOTHING;

INSERT INTO equipment_field_options (field_id, parent_id, value, label, sort_order)
SELECT model_field.id, parent_option.id, 'l3150', 'L3150', 20
FROM equipment_type_fields model_field
JOIN equipment_types t ON t.id = model_field.type_id
JOIN equipment_type_fields manufacturer_field
  ON manufacturer_field.type_id = t.id AND manufacturer_field.field_key = 'manufacturer'
JOIN equipment_field_options parent_option
  ON parent_option.field_id = manufacturer_field.id AND parent_option.value = 'epson'
WHERE t.code = 'printer' AND model_field.field_key = 'model'
ON CONFLICT (field_id, parent_id, value) DO NOTHING;

INSERT INTO equipment_field_options (field_id, parent_id, value, label, sort_order)
SELECT model_field.id, parent_option.id, 'ir1018', 'iR1018', 10
FROM equipment_type_fields model_field
JOIN equipment_types t ON t.id = model_field.type_id
JOIN equipment_type_fields manufacturer_field
  ON manufacturer_field.type_id = t.id AND manufacturer_field.field_key = 'manufacturer'
JOIN equipment_field_options parent_option
  ON parent_option.field_id = manufacturer_field.id AND parent_option.value = 'canon'
WHERE t.code = 'printer' AND model_field.field_key = 'model'
ON CONFLICT (field_id, parent_id, value) DO NOTHING;

INSERT INTO equipment_field_options (field_id, parent_id, value, label, sort_order)
SELECT model_field.id, parent_option.id, 'mf3228', 'MF3228', 20
FROM equipment_type_fields model_field
JOIN equipment_types t ON t.id = model_field.type_id
JOIN equipment_type_fields manufacturer_field
  ON manufacturer_field.type_id = t.id AND manufacturer_field.field_key = 'manufacturer'
JOIN equipment_field_options parent_option
  ON parent_option.field_id = manufacturer_field.id AND parent_option.value = 'canon'
WHERE t.code = 'printer' AND model_field.field_key = 'model'
ON CONFLICT (field_id, parent_id, value) DO NOTHING;
