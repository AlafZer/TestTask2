-- name: CreateComment :exec
INSERT INTO task_comments (
    task_id,
    user_id,
    comment
)
VALUES (
    sqlc.arg(task_id),
    sqlc.arg(user_id),
    sqlc.arg(comment)
);

-- name: GetCommentsByID :many
SELECT *
FROM task_comments
WHERE task_id = sqlc.arg(task_id)
ORDER BY id DESC;