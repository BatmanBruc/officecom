ALTER TABLE users
    ADD COLUMN IF NOT EXISTS inn varchar(12) NOT NULL DEFAULT '';

ALTER TABLE orders
    ADD COLUMN IF NOT EXISTS work_start_date date;
