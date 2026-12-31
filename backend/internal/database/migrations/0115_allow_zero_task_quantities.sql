ALTER TABLE task_services
    DROP CONSTRAINT IF EXISTS task_services_quantity_check;

ALTER TABLE task_services
    ADD CONSTRAINT task_services_quantity_check CHECK (quantity >= 0);

ALTER TABLE task_products
    DROP CONSTRAINT IF EXISTS task_products_quantity_check;

ALTER TABLE task_products
    ADD CONSTRAINT task_products_quantity_check CHECK (quantity >= 0);
