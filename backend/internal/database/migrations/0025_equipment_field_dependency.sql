-- Зависимость поля от другого поля того же типа.
ALTER TABLE equipment_type_fields
    ADD COLUMN IF NOT EXISTS depends_on_field_id bigint;

ALTER TABLE equipment_type_fields
    ADD CONSTRAINT fk_equipment_type_fields_depends_on
    FOREIGN KEY (depends_on_field_id) REFERENCES equipment_type_fields (id)
    ON DELETE SET NULL;

CREATE INDEX IF NOT EXISTS idx_equipment_type_fields_depends_on
    ON equipment_type_fields (depends_on_field_id);

-- Пример: модель зависит от производителя.
UPDATE equipment_type_fields AS child
SET depends_on_field_id = parent.id
FROM equipment_type_fields AS parent
JOIN equipment_types AS t ON t.id = parent.type_id
WHERE child.type_id = parent.type_id
  AND child.field_key = 'model'
  AND parent.field_key = 'manufacturer'
  AND child.depends_on_field_id IS NULL;
