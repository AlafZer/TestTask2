-- name: CreateUser :exec
INSERT INTO users (
    email,
    password,
    name
)
VALUES (
    sqlc.arg(email),
    sqlc.arg(password),
    sqlc.arg(name)
);

-- name: GetByEmail :one
SELECT
    id,
    email,
    password,
    name,
    created_at
FROM users
WHERE email = sqlc.arg(email);
