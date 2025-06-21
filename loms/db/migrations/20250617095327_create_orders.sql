-- +goose Up
SELECT 'up SQL query';

CREATE TABLE IF NOT EXISTS order_statuses (
    id BIGSERIAL PRIMARY KEY,
    code VARCHAR(32) UNIQUE NOT NULL,
    response_code VARCHAR(32) UNIQUE NOT NULL,
    name VARCHAR(64) NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
    );

CREATE TABLE IF NOT EXISTS orders (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL,
    status_id SMALLINT NOT NULL REFERENCES order_statuses(id),
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS order_items (
    order_id BIGINT NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    sku BIGINT NOT NULL,
    item_count INTEGER NOT NULL,
    PRIMARY KEY (order_id, sku)
    );

TRUNCATE TABLE order_statuses, orders, order_items CASCADE;

INSERT INTO order_statuses (code, name, response_code) VALUES
    ('new', 'Новый', 'new'),
    ('awaiting payment', 'Ожидает оплаты', 'awaiting payment'),
    ('payed', 'Оплачен', 'payed'),
    ('failed', 'Ошибка', 'failed'),
    ('cancelled', 'Отменён', 'cancelled');

CREATE INDEX IF NOT EXISTS idx_orders_user_id ON orders(user_id);
CREATE INDEX IF NOT EXISTS idx_orders_status_id ON orders(status_id);
CREATE INDEX IF NOT EXISTS idx_order_items_order_id ON order_items(order_id);

-- +goose Down
SELECT 'down SQL query';
DROP TABLE IF EXISTS order_items;
DROP TABLE IF EXISTS orders;
DROP TABLE IF EXISTS order_statuses;