-- «Общая» задача не должна содержать предустановленных услуг: услуга
-- выбирается только если она явно настроена в типе задачи.
DELETE FROM task_type_services
WHERE task_type_id = (
    SELECT id FROM task_types WHERE code = 'ordinary'
);

DELETE FROM task_type_service_groups
WHERE task_type_id = (
    SELECT id FROM task_types WHERE code = 'ordinary'
)
  AND code = 'services';
