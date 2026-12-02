-- Комментарий к заявке на обслуживание картриджа.
ALTER TABLE cartridge_maintenances
    ADD COLUMN IF NOT EXISTS comment text;
