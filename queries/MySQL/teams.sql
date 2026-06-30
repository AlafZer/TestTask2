-- name: CreateTeam :one
INSERT INTO teams (name, created_by) VALUES ($1, $2) RETURNING *;