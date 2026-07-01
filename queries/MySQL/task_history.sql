-- name: CreateEvent :exec
INSERT INTO task_history (
    name,
    descr,
    assignee_id,
    team_id,
    updated_by,
    status,
    type,
    created_by
)
VALUES (
    sqlc.narg(name),
    sqlc.narg(descr),
    sqlc.narg(assignee_id),
    sqlc.narg(team_id),
    sqlc.arg(updated_by),
    sqlc.narg(status),
    sqlc.arg(type),
    sqlc.arg(created_by)
);

-- name: GetTaskHistoryByID :many
SELECT *
FROM task_history AS th
WHERE th.task_id = sqlc.arg(task_id)
ORDER BY id DESC
LIMIT ?
OFFSET ?;
