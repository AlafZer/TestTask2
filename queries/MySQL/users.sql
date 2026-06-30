-- name: CreateUser :exec
INSERT INTO users (email, password, name) VALUES ($1, $2, $3);

-- name: GetByEmail :one
SELECT id, email, password, name, created_at FROM users WHERE email = $1;