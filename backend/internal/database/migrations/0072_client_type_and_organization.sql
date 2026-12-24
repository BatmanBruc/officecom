ALTER TABLE users
    ADD COLUMN IF NOT EXISTS client_type varchar(20) NOT NULL DEFAULT 'individual';
ALTER TABLE users
    ADD COLUMN IF NOT EXISTS organization_name varchar(255) NOT NULL DEFAULT '';

ALTER TABLE users
    DROP CONSTRAINT IF EXISTS chk_users_client_type;
ALTER TABLE users
    ADD CONSTRAINT chk_users_client_type
    CHECK (client_type IN ('individual', 'organization'));
