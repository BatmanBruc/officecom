-- Полная базовая схема приложения.
-- Все таблицы создаются здесь; AutoMigrate больше не используется.

CREATE TABLE IF NOT EXISTS users (
    id uuid NOT NULL,
    role varchar(20) NOT NULL,
    last_name varchar(100) NOT NULL DEFAULT '',
    first_name varchar(100) NOT NULL DEFAULT '',
    middle_name varchar(100) NOT NULL DEFAULT '',
    email varchar(255) NOT NULL,
    phone varchar(32),
    password_hash varchar(255) NOT NULL,
    is_active boolean NOT NULL DEFAULT true,
    created_at timestamptz,
    updated_at timestamptz,
    CONSTRAINT users_pkey PRIMARY KEY (id),
    CONSTRAINT chk_users_role CHECK (role IN ('client', 'engineer', 'manager', 'admin'))
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_users_email ON users (email);
CREATE INDEX IF NOT EXISTS idx_users_role ON users (role);

CREATE TABLE IF NOT EXISTS services (
    id uuid NOT NULL,
    slug varchar(80) NOT NULL,
    name varchar(200) NOT NULL,
    description text,
    technical_doc_url varchar(500),
    base_price bigint NOT NULL DEFAULT 0,
    currency varchar(3) NOT NULL DEFAULT 'RUB',
    options jsonb NOT NULL DEFAULT '[]'::jsonb,
    is_active boolean NOT NULL DEFAULT true,
    sort_order bigint NOT NULL DEFAULT 0,
    created_at timestamptz,
    updated_at timestamptz,
    CONSTRAINT services_pkey PRIMARY KEY (id)
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_services_slug ON services (slug);
CREATE INDEX IF NOT EXISTS idx_services_is_active ON services (is_active);

CREATE TABLE IF NOT EXISTS engineer_competencies (
    user_id uuid NOT NULL,
    service_id uuid NOT NULL,
    CONSTRAINT engineer_competencies_pkey PRIMARY KEY (user_id, service_id),
    CONSTRAINT fk_engineer_competencies_user FOREIGN KEY (user_id) REFERENCES users (id),
    CONSTRAINT fk_engineer_competencies_service FOREIGN KEY (service_id) REFERENCES services (id)
);

CREATE TABLE IF NOT EXISTS refresh_tokens (
    id uuid NOT NULL,
    user_id uuid NOT NULL,
    token_hash varchar(64) NOT NULL,
    expires_at timestamptz NOT NULL,
    revoked_at timestamptz,
    user_agent varchar(255),
    ip varchar(64),
    created_at timestamptz,
    CONSTRAINT refresh_tokens_pkey PRIMARY KEY (id),
    CONSTRAINT fk_refresh_tokens_user FOREIGN KEY (user_id) REFERENCES users (id) ON UPDATE CASCADE ON DELETE CASCADE
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_refresh_tokens_token_hash ON refresh_tokens (token_hash);
CREATE INDEX IF NOT EXISTS idx_refresh_tokens_user_id ON refresh_tokens (user_id);
CREATE INDEX IF NOT EXISTS idx_refresh_tokens_expires_at ON refresh_tokens (expires_at);

CREATE TABLE IF NOT EXISTS password_reset_tokens (
    id uuid NOT NULL,
    user_id uuid NOT NULL,
    token_hash varchar(64) NOT NULL,
    expires_at timestamptz NOT NULL,
    used_at timestamptz,
    created_at timestamptz,
    CONSTRAINT password_reset_tokens_pkey PRIMARY KEY (id),
    CONSTRAINT fk_password_reset_tokens_user FOREIGN KEY (user_id) REFERENCES users (id) ON UPDATE CASCADE ON DELETE CASCADE
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_password_reset_tokens_token_hash ON password_reset_tokens (token_hash);
CREATE INDEX IF NOT EXISTS idx_password_reset_tokens_user_id ON password_reset_tokens (user_id);
CREATE INDEX IF NOT EXISTS idx_password_reset_tokens_expires_at ON password_reset_tokens (expires_at);

CREATE TABLE IF NOT EXISTS orders (
    id uuid NOT NULL,
    external_id varchar(64),
    number varchar(32),
    master varchar(200),
    public_token varchar(64) NOT NULL,
    client_id uuid,
    manager_id uuid,
    engineer_id uuid,
    fulfillment_type varchar(20) NOT NULL,
    address varchar(500),
    contact_name varchar(200) NOT NULL,
    contact_phone varchar(32) NOT NULL,
    comment text,
    is_asap boolean NOT NULL DEFAULT false,
    due_date timestamptz,
    status varchar(20) NOT NULL DEFAULT 'new',
    payment_method varchar(20) NOT NULL DEFAULT 'cash',
    payment_status varchar(20) NOT NULL DEFAULT 'unpaid',
    total_price bigint NOT NULL DEFAULT 0,
    currency varchar(3) NOT NULL DEFAULT 'RUB',
    paid_at timestamptz,
    created_at timestamptz,
    updated_at timestamptz,
    CONSTRAINT orders_pkey PRIMARY KEY (id),
    CONSTRAINT chk_orders_fulfillment_type CHECK (fulfillment_type IN ('pickup', 'remote', 'delivery')),
    CONSTRAINT chk_orders_status CHECK (status IN (
        'new', 'ready_for_work', 'waiting', 'return_to_client',
        'issued', 'ready', 'return_from_client', 'in_work'
    )),
    CONSTRAINT chk_orders_payment_method CHECK (payment_method IN ('cash', 'online')),
    CONSTRAINT chk_orders_payment_status CHECK (payment_status IN ('unpaid', 'paid', 'refunded')),
    CONSTRAINT fk_orders_client FOREIGN KEY (client_id) REFERENCES users (id) ON UPDATE CASCADE ON DELETE SET NULL,
    CONSTRAINT fk_orders_manager FOREIGN KEY (manager_id) REFERENCES users (id) ON UPDATE CASCADE ON DELETE SET NULL,
    CONSTRAINT fk_orders_engineer FOREIGN KEY (engineer_id) REFERENCES users (id) ON UPDATE CASCADE ON DELETE SET NULL
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_orders_public_token ON orders (public_token);

CREATE TABLE IF NOT EXISTS order_equipments (
    id uuid NOT NULL,
    order_id uuid NOT NULL,
    name varchar(200) NOT NULL,
    model varchar(200),
    barcode varchar(200) NOT NULL,
    serial_number varchar(200),
    comment varchar(500),
    created_at timestamptz,
    updated_at timestamptz,
    CONSTRAINT order_equipments_pkey PRIMARY KEY (id),
    CONSTRAINT fk_orders_equipment FOREIGN KEY (order_id) REFERENCES orders (id) ON UPDATE CASCADE ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_order_equipments_order_id ON order_equipments (order_id);

CREATE TABLE IF NOT EXISTS order_items (
    id uuid NOT NULL,
    order_id uuid NOT NULL,
    service_id uuid NOT NULL,
    service_name varchar(200) NOT NULL,
    technical_doc_url varchar(500),
    options jsonb NOT NULL DEFAULT '[]'::jsonb,
    quantity bigint NOT NULL DEFAULT 1,
    unit_price bigint NOT NULL DEFAULT 0,
    total_price bigint NOT NULL DEFAULT 0,
    work_done text,
    completed_at timestamptz,
    position bigint NOT NULL DEFAULT 0,
    created_at timestamptz,
    updated_at timestamptz,
    CONSTRAINT order_items_pkey PRIMARY KEY (id),
    CONSTRAINT chk_order_items_quantity CHECK (quantity > 0),
    CONSTRAINT fk_orders_items FOREIGN KEY (order_id) REFERENCES orders (id) ON UPDATE CASCADE ON DELETE CASCADE,
    CONSTRAINT fk_order_items_service FOREIGN KEY (service_id) REFERENCES services (id) ON UPDATE CASCADE ON DELETE RESTRICT
);

CREATE INDEX IF NOT EXISTS idx_order_items_order_id ON order_items (order_id);
CREATE INDEX IF NOT EXISTS idx_order_items_service_id ON order_items (service_id);

CREATE TABLE IF NOT EXISTS order_status_histories (
    id bigserial NOT NULL,
    order_id uuid NOT NULL,
    status varchar(20) NOT NULL,
    comment text,
    changed_by_id uuid,
    created_at timestamptz,
    CONSTRAINT order_status_histories_pkey PRIMARY KEY (id),
    CONSTRAINT fk_orders_status_history FOREIGN KEY (order_id) REFERENCES orders (id) ON UPDATE CASCADE ON DELETE CASCADE,
    CONSTRAINT fk_order_status_histories_changed_by FOREIGN KEY (changed_by_id) REFERENCES users (id) ON UPDATE CASCADE ON DELETE SET NULL
);

CREATE INDEX IF NOT EXISTS idx_order_status_histories_order_id ON order_status_histories (order_id);
CREATE INDEX IF NOT EXISTS idx_order_status_histories_changed_by_id ON order_status_histories (changed_by_id);

CREATE TABLE IF NOT EXISTS notifications (
    id uuid NOT NULL,
    user_id uuid NOT NULL,
    order_id uuid,
    type varchar(40) NOT NULL,
    channel varchar(20) NOT NULL DEFAULT 'in_app',
    status varchar(20) NOT NULL DEFAULT 'pending',
    title varchar(200) NOT NULL,
    message text NOT NULL,
    payload jsonb NOT NULL DEFAULT '{}'::jsonb,
    read_at timestamptz,
    sent_at timestamptz,
    created_at timestamptz,
    updated_at timestamptz,
    CONSTRAINT notifications_pkey PRIMARY KEY (id),
    CONSTRAINT chk_notifications_channel CHECK (channel IN ('in_app', 'email', 'sms', 'telegram')),
    CONSTRAINT chk_notifications_status CHECK (status IN ('pending', 'sent', 'failed')),
    CONSTRAINT fk_notifications_user FOREIGN KEY (user_id) REFERENCES users (id) ON UPDATE CASCADE ON DELETE CASCADE,
    CONSTRAINT fk_notifications_order FOREIGN KEY (order_id) REFERENCES orders (id) ON UPDATE CASCADE ON DELETE SET NULL
);

CREATE INDEX IF NOT EXISTS idx_notifications_user_id ON notifications (user_id);
CREATE INDEX IF NOT EXISTS idx_notifications_order_id ON notifications (order_id);
CREATE INDEX IF NOT EXISTS idx_notifications_type ON notifications (type);
CREATE INDEX IF NOT EXISTS idx_notifications_status ON notifications (status);
CREATE INDEX IF NOT EXISTS idx_notifications_read_at ON notifications (read_at);
CREATE INDEX IF NOT EXISTS idx_notifications_created_at ON notifications (created_at);
