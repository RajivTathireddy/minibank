-- name: CreateUser :one
INSERT INTO users (
    id,name,created_at,email,hash) VALUES (
        $1,$2,now(),$3,$4
) RETURNING *;

-- name: GetUserById :one
SELECT * FROM users WHERE id = $1;

-- name: GetUserbyEmail :one
SELECT * FROM users WHERE email = $1;


-- name: DeleteUserbyEmail :exec
DELETE FROM users WHERE email = $1;