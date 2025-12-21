-- +goose Up
CREATE INDEX index_users_id ON users (id);
CREATE INDEX index_users_email ON users (email);

CREATE INDEX index_accounts_id ON accounts (id);
CREATE INDEX index_accounts_user_id ON accounts (user_id);

CREATE INDEX index_transfers_id ON transfers (id);
CREATE INDEX index_transfers_from_account_id ON transfers (from_acc_id);
CREATE INDEX index_transfers_to_account_id ON transfers (to_acc_id);



-- +goose Down
DROP INDEX index_users_id ON users;
DROP INDEX index_users_email ON users;

DROP INDEX index_accounts_id ON accounts;
DROP INDEX index_accounts_user_id ON accounts;

DROP INDEX index_transfers_id ON transfers;
DROP INDEX index_transfers_account_ids ON transfers;

