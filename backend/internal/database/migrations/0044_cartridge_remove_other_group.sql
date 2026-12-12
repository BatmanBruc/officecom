-- Убираем группу «Прочее» из шаблона «Работа с картриджем».
DELETE FROM task_type_products
WHERE task_type_id = '11111111-1111-4111-8111-111111111111'
  AND product_type_id = (SELECT id FROM product_types WHERE code = 'other');
