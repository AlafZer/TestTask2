-- name: InviteTheUser :exec
INSERT INTO team_members (
    user_id,
    team_id
)
VALUES (
    sqlc.arg(user_id),
    sqlc.arg(team_id)
);

-- name: GetAllTeamsByUserID :many
SELECT
    tm.team_id AS team_id,
    t.name AS name,
    t.created_by AS created_by,
    t.created_at AS created_at
FROM team_members AS tm
LEFT JOIN teams AS t
    ON t.id = tm.team_id
WHERE tm.user_id = sqlc.arg(user_id)
LIMIT ?
OFFSET ?;

-- name: CheckUserAndAssigneeAreTeammates :one
WITH cte_teammates AS (
    SELECT user_id
    FROM team_members
    WHERE team_id = sqlc.arg(team_id)
      AND user_id IN (
          sqlc.arg(user_id_1),
          sqlc.arg(user_id_2)
      )
)
SELECT COUNT(DISTINCT user_id) = 2
FROM cte_teammates;

-- name: IsMember :one
SELECT EXISTS (
    SELECT 1
    FROM team_members
    WHERE user_id = sqlc.arg(user_id)
      AND team_id = sqlc.arg(team_id)
);
