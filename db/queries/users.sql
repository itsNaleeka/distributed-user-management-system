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