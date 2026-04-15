-- name: CreateUser :one
INSERT INTO users (
    first_name,
    last_name,
    email,
    phone,
    age,
    status
) values (
    $1, 
    $2, 
    $3, 
    $4, 
    $5, 
    $6
)
RETURNING *;


-- name: GetUser :one
SELECT * FROM users
WHERE user_id = $1 LIMIT 1;


-- name: ListUsers :many
SELECT * FROM users 
ORDER BY created_at DESC;

-- name: UpdateUser :one
UPDATE users
SET 
    first_name = COALESCE($2, first_name),
    last_name = COALESCE($3, last_name),
    email = COALESCE($4, email),
    phone = $5,
    age = $6,
    status = COALESCE($7, status),
    updated_at = NOW()
WHERE user_id =$1
RETURNING *;

-- name: DeleteUser :exec
DELETE FROM users
WHERE user_id = $1;
