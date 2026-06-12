-- +goose Up
CREATE TABLE items (
    id           BIGSERIAL PRIMARY KEY,
    category_id  BIGINT NOT NULL REFERENCES categories(id),
    name         VARCHAR(150) NOT NULL,
    description  TEXT,
    price        INTEGER NOT NULL,
    is_available BOOLEAN NOT NULL DEFAULT TRUE,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ
);

-- +goose Down
DROP TABLE IF EXISTS items;
