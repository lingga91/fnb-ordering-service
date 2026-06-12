-- +goose Up
CREATE TYPE order_status AS ENUM ('received', 'preparing', 'ready', 'completed');

CREATE TABLE orders (
    id           BIGSERIAL PRIMARY KEY,
    status       order_status NOT NULL DEFAULT 'received',
    total_amount INTEGER NOT NULL,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ
);

-- +goose Down
DROP TABLE IF EXISTS orders;
DROP TYPE IF EXISTS order_status;
