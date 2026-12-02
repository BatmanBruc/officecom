-- Клиент может быть не зарегистрирован: храним его имя и телефон.
ALTER TABLE client_equipment
    ALTER COLUMN client_id DROP NOT NULL;

ALTER TABLE client_equipment
    ADD COLUMN IF NOT EXISTS client_name text NOT NULL DEFAULT '';

ALTER TABLE client_equipment
    ADD COLUMN IF NOT EXISTS client_phone text NOT NULL DEFAULT '';
