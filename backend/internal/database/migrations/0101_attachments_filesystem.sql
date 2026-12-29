ALTER TABLE attachments
    ADD COLUMN IF NOT EXISTS storage_path text NOT NULL DEFAULT '';

ALTER TABLE attachments
    ALTER COLUMN data DROP NOT NULL;
