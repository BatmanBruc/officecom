ALTER TABLE products
ADD COLUMN IF NOT EXISTS external_barcode TEXT NOT NULL DEFAULT '';

CREATE INDEX IF NOT EXISTS idx_products_external_barcode ON products (external_barcode);
