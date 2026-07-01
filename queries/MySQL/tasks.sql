-- name: CreateTask :execresult
INSERT INTO tasks (
    name,
    descr,
    assignee_id,
    team_id,
    created_by
)
VALUES (
    sqlc.arg(name),
    sqlc.arg(descr),
    sqlc.arg(assignee_id),
    sqlc.arg(team_id),
    sqlc.arg(created_by)
);

-- name: UpdateTask :exec
UPDATE tasks
SET
    name = COALESCE(sqlc.narg(name), name),
    descr = COALESCE(sqlc.narg(descr), descr),
    team_id = COALESCE(sqlc.narg(team_id), team_id),
    status = COALESCE(sqlc.narg(status), status)
WHERE id = sqlc.arg(task_id)
  AND (
      created_by = sqlc.arg(user_id)
      OR assignee_id = sqlc.arg(user_id)
  );

-- name: GetTasks :many
SELECT *
FROM tasks
WHERE
    (sqlc.narg(team_id) IS NULL OR team_id = sqlc.narg(team_id))
    AND (sqlc.narg(status) IS NULL OR status = sqlc.narg(status))
    AND (sqlc.narg(assignee_id) IS NULL OR assignee_id = sqlc.narg(assignee_id))
ORDER BY id ASC
LIMIT ?
OFFSET ?;

-- name: IsAssigneeOrCreator :one
SELECT EXISTS (
    SELECT 1
    FROM tasks
    WHERE id = sqlc.arg(task_id)
      AND (
          sqlc.arg(user_id) = assignee_id
          OR sqlc.arg(user_id) = created_by
      )
);

-- name: GetTaskByID :one
SELECT *
FROM tasks
WHERE id = sqlc.arg(task_id);
