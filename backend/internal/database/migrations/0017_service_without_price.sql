-- Признак «без цены» для услуги.
ALTER TABLE services
    ADD COLUMN IF NOT EXISTS without_price boolean NOT NULL DEFAULT false;
