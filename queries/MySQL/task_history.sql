-- name: CreateEvent :exec
INSERT INTO task_history (name,
                           descr,
                           assignee_id,
                           team_id,
                           updated_by,
                           status,
                           type,
                           created_by)
    VALUES ($1, $2, $3, $4, $5, $6, $7, $8);

-- name: GetTaskHistoryByID :many
SELECT * FROM task_history th WHERE th.task_id = $1 ORDER BY id DESC LIMIT $2 OFFSET $3;