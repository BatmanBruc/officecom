-- Цены товаров и действий: копейки → дробные рубли.

ALTER TABLE products
    ALTER COLUMN price TYPE numeric(12,2)
    USING (price::numeric / 100);

ALTER TABLE products
    ALTER COLUMN price SET DEFAULT 0;

ALTER TABLE actions
    ALTER COLUMN price TYPE numeric(12,2)
    USING (price::numeric / 100);

ALTER TABLE actions
    ALTER COLUMN price SET DEFAULT 0;
