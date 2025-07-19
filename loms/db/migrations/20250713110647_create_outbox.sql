-- +goose Up
SELECT 'up SQL query';

CREATE TABLE IF NOT EXISTS outbox (
id         BIGSERIAL PRIMARY KEY,
created_at TIMESTAMP NOT NULL DEFAULT NOW(),
sent_at    TIMESTAMP,
status     TEXT      NOT NULL DEFAULT 'new',
topic      TEXT      NOT NULL,
key        TEXT,
payload    JSONB     NOT NULL
);

CREATE INDEX IF NOT EXISTS outbox_status_idx ON outbox (status);

-- +goose Down
SELECT 'down SQL query';

DROP TABLE IF EXISTS stocks;