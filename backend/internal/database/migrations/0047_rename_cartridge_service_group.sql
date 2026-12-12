-- Переименовываем группу услуг в шаблоне «Работа с картриджем».
UPDATE task_type_service_groups
SET name = 'Услуга'
WHERE task_type_id = '11111111-1111-4111-8111-111111111111'
  AND code = 'cartridge_work';
