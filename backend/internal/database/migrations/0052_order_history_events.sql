-- Журнал событий заказа хранится в таймлайне статусов.
-- Пустой event_type означает обычную смену статуса.
ALTER TABLE order_status_histories
    ADD COLUMN IF NOT EXISTS event_type varchar(40) NOT NULL DEFAULT '';
