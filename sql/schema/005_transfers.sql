-- +goose Up
CREATE TABLE transfers (
    id UUID PRIMARY KEY,
    from_acc_id UUID NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
    to_acc_id UUID NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
    amount BIGINT NOT NULL,
    created_at TIMESTAMP NOT NULL
);

-- +goose Down
DROP TABLE transfers;