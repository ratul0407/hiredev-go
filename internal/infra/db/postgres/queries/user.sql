-- name: CreateUser :one
INSERT INTO users(name,email,password) VALUES ($1, $2, $3) RETURNING *;

-- name: FindUserById :one
SELECT * FROM users WHERE id = $1;


-- name: FindUserByEmail :one
SELECT * FROM users WHERE email = $1;
