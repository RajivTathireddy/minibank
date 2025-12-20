-- name: CreateAccount :one
INSERT INTO accounts (
    id,user_id,created_at,balance) VALUES (
        $1,$2,now(),$3
) RETURNING *;

-- name: DeleteAccountbyID :execrows
DELETE FROM accounts WHERE id = $1;


-- name: GetAccountById :one
SELECT id, user_id, created_at, balance FROM accounts WHERE id = $1;


-- name: GetAccountsByUserId :many
SELECT id, user_id, created_at, balance FROM accounts WHERE user_id = $1;

-- name: UpdateAccountBalance :one
UPDATE accounts SET balance = balance + $1 WHERE id = $2 AND user_id = $3 RETURNING *;