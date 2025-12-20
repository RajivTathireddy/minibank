-- name: CreateTransfer :one
INSERT INTO transfers (
    id,from_acc_id,to_acc_id,amount,created_at) VALUES (
        $1,$2,$3,$4,now()
) RETURNING *;

-- name: DeleteTransferbyID :execrows
DELETE FROM transfers WHERE id = $1;


-- name: GetTransferById :one
SELECT id, from_acc_id, to_acc_id, amount, created_at FROM transfers WHERE id = $1;


-- name: GettransfersByAccountId :many
SELECT id, from_acc_id, to_acc_id, amount, created_at FROM transfers WHERE from_acc_id = $1 OR to_acc_id = $1;
