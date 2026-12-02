-- Переход со старого users.full_name на отдельные ФИО.
DO $$
BEGIN
    IF EXISTS (
        SELECT 1
        FROM information_schema.columns
        WHERE table_name = 'users' AND column_name = 'full_name'
    ) THEN
        UPDATE users
        SET first_name = full_name
        WHERE (first_name IS NULL OR first_name = '')
          AND (last_name IS NULL OR last_name = '');

        ALTER TABLE users DROP COLUMN full_name;
    END IF;
END $$;
