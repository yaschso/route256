-- +goose Up
SELECT 'up SQL query';

CREATE TABLE IF NOT EXISTS stocks (
    sku BIGINT PRIMARY KEY,
    total_count INTEGER NOT NULL CHECK (total_count >= 0),
    reserved INTEGER NOT NULL CHECK (reserved >= 0 AND reserved <= total_count),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

TRUNCATE TABLE stocks;

CREATE INDEX IF NOT EXISTS idx_stocks_sku ON stocks(sku);

INSERT INTO stocks (sku, total_count, reserved) VALUES
    (139275865, 65534, 0),
    (2956315, 100, 30),
    (1076963, 100, 35),
    (135717466, 100, 20),
    (135937324, 100, 30),
    (1625903, 10000, 0),
    (1148162, 100, 0),
    (2958025, 100, 0),
    (3596599, 100, 0),
    (3618852, 100, 0),
    (4288068, 100, 0),
    (4465995, 100, 0),
    (30816475, 100, 0),
    (2618151, 100, 0);

-- +goose Down
SELECT 'down SQL query';

DROP TABLE IF EXISTS stocks;