-- Привязка картриджа к клиенту, описание и связь позиции заказа с картриджем.

ALTER TABLE cartridges
    ADD COLUMN IF NOT EXISTS client_id uuid,
    ADD COLUMN IF NOT EXISTS description text;

ALTER TABLE cartridges
    ADD CONSTRAINT fk_cartridges_client
    FOREIGN KEY (client_id) REFERENCES users (id)
    ON UPDATE CASCADE ON DELETE SET NULL;

CREATE INDEX IF NOT EXISTS idx_cartridges_client_id ON cartridges (client_id);

ALTER TABLE order_items
    ADD COLUMN IF NOT EXISTS cartridge_id uuid;

ALTER TABLE order_items
    ADD CONSTRAINT fk_order_items_cartridge
    FOREIGN KEY (cartridge_id) REFERENCES cartridges (id)
    ON UPDATE CASCADE ON DELETE SET NULL;

CREATE INDEX IF NOT EXISTS idx_order_items_cartridge_id ON order_items (cartridge_id);
