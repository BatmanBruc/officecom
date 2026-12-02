-- Название привязки и запрет удаления оборудования, пока оно закреплено за клиентом.
ALTER TABLE client_equipment
    ADD COLUMN IF NOT EXISTS name text NOT NULL DEFAULT '';

ALTER TABLE client_equipment
    DROP CONSTRAINT IF EXISTS client_equipment_equipment_id_fkey;

ALTER TABLE client_equipment
    ADD CONSTRAINT client_equipment_equipment_id_fkey
    FOREIGN KEY (equipment_id) REFERENCES equipment (id)
    ON UPDATE CASCADE ON DELETE RESTRICT;
