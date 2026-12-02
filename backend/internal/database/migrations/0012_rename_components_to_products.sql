-- Переименование справочника комплектующих в товары.

ALTER TABLE components RENAME TO products;

ALTER TABLE products RENAME CONSTRAINT components_pkey TO products_pkey;
ALTER TABLE products RENAME CONSTRAINT chk_components_barcode_ean13 TO chk_products_barcode_ean13;

ALTER INDEX IF EXISTS idx_components_barcode RENAME TO idx_products_barcode;
ALTER INDEX IF EXISTS idx_components_name RENAME TO idx_products_name;
ALTER INDEX IF EXISTS idx_components_manufacturer RENAME TO idx_products_manufacturer;
ALTER INDEX IF EXISTS idx_components_vendor RENAME TO idx_products_vendor;
