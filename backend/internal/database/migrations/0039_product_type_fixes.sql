-- Уточняем группы существующих товаров.
UPDATE products
SET product_type_id = (SELECT id FROM product_types WHERE code = 'toner')
WHERE product_type_id IS NULL OR product_type_id = (SELECT id FROM product_types WHERE code = 'other')
  AND name ILIKE '%тонер%';
