-- +goose Up
CREATE TABLE accounts (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    created_at TIMESTAMP NOT NULL,
    balance BIGINT NOT NULL DEFAULT 0
);

-- +goose Down
DROP TABLE accounts;
