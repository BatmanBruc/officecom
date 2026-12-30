UPDATE task_types
SET name = 'По умолчанию'
WHERE code = 'ordinary';

UPDATE tasks
SET task_type_name = 'По умолчанию'
WHERE task_type_id = (
    SELECT id FROM task_types WHERE code = 'ordinary'
);
