-- После объединения справочников обновляем идентификаторы типов
-- в уже сохранённых товарах задач.
UPDATE task_products tp
SET product_type_id = ttp.product_type_id
FROM task_type_products ttp
WHERE tp.task_type_product_id = ttp.id
  AND tp.product_type_id IS DISTINCT FROM ttp.product_type_id;
