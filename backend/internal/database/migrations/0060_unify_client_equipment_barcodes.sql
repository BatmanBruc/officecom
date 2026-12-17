-- У клиентского картриджа должен быть один штрихкод: синхронизируем
-- оборудование и его привязку к клиенту.
UPDATE equipment e
SET barcode = ce.barcode
FROM client_equipment ce
WHERE ce.equipment_id = e.id
  AND (e.barcode IS NULL OR btrim(e.barcode) = '')
  AND btrim(ce.barcode) <> ''
  AND NOT EXISTS (
      SELECT 1
      FROM equipment other
      WHERE other.id <> e.id AND other.barcode = ce.barcode
  );

UPDATE client_equipment ce
SET barcode = e.barcode
FROM equipment e
WHERE ce.equipment_id = e.id
  AND e.barcode IS NOT NULL
  AND btrim(e.barcode) <> ''
  AND ce.barcode <> e.barcode
  AND NOT EXISTS (
      SELECT 1
      FROM client_equipment other
      WHERE other.id <> ce.id AND other.barcode = e.barcode
  );

UPDATE task_equipment te
SET equipment_barcode = ce.barcode
FROM client_equipment ce
WHERE te.client_equipment_id = ce.id
  AND te.equipment_barcode <> ce.barcode;
