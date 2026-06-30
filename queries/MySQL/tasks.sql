-- name: CreateTask :one
INSERT INTO tasks (name, descr, assignee_id, team_id, created_by) VALUES ($1, $2, $3, $4, $5) RETURNING *;

-- name: UpdateTask :one
UPDATE tasks
SET
    name = COALESCE(sqlc.narg(name), name),
    descr = COALESCE(sqlc.narg(descr), descr),
    team_id = COALESCE(sqlc.narg(team_id), team_id),
    status = COALESCE(sqlc.narg(status), status)
WHERE id = sqlc.arg(task_id) AND (created_by = sqlc.arg(user_id) OR assignee_id = sqlc.arg(user_id)) RETURNING *;

-- name: GetTasks :many
SELECT *
FROM tasks
WHERE
    (sqlc.narg(team_id) IS NULL OR team_id = sqlc.narg(team_id))
  AND (sqlc.narg(status) IS NULL OR status = sqlc.narg(status))
  AND (sqlc.narg(assignee_id) IS NULL OR assignee_id = sqlc.narg(assignee_id))
ORDER BY id ASC LIMIT $1 OFFSET $2;