-- Переименовываем универсальный тип задачи.
UPDATE task_types
SET name = 'Общая'
WHERE code = 'ordinary';
