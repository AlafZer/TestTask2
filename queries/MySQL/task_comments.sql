-- name: CreateComment :one
INSERT INTO task_comments (task_id, user_id, comment) VALUES ($1, $2, $3) RETURNING *;

-- name: GetCommentsByID :many
SELECT * FROM task_comments WHERE task_id = $1 ORDER BY id DESC;