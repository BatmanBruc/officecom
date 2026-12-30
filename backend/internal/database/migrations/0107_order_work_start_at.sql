ALTER TABLE orders
    ALTER COLUMN work_start_date TYPE timestamptz
    USING (work_start_date::timestamp AT TIME ZONE 'UTC');
