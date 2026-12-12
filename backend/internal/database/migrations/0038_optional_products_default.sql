-- Товары в типе задачи по умолчанию необязательны.
ALTER TABLE task_type_products
    ALTER COLUMN required SET DEFAULT FALSE;
