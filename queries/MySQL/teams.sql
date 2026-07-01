-- name: CreateTeam :one
INSERT INTO teams (name, created_by) VALUES ($1, $2) RETURNING *;

-- name: IsAdmin :one
SELECT EXISTS (
    SELECT * FROM teams WHERE created_by = $1 AND id = $2
);