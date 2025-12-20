-- name: CreateEntry :one
INSERT INTO entries (
    id,account_id,amount,created_at) VALUES (
        $1,$2,$3,now()
) RETURNING *;

-- name: DeleteEntrybyID :execrows
DELETE FROM entries WHERE id = $1;


-- name: GetEntryById :one
SELECT id, account_id, amount, created_at FROM entries WHERE id = $1;


-- name: GetentriesByAccountId :many
SELECT id, account_id, amount, created_at FROM entries WHERE account_id = $1;
