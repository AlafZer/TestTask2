-- name: InviteTheUser :exec
INSERT INTO team_members (user_id, team_id) VALUES (sqlc.arg(user_id), sqlc.arg(team_id));

-- name: GetAllTeamsByUserID :many
SELECT tm.team_id team_id, t.name name, t.created_by created_by, t.created_at created_at FROM team_members tm
    LEFT JOIN teams t ON t.id = tm.team_id WHERE tm.user_id = sqlc.arg(user_id) LIMIT $1 OFFSET $2;

-- name: CheckUserAndAssigneeAreTeammates :one
WITH CTE_teammates AS (
    SELECT user_id FROM team_members WHERE team_id = sqlc.arg(team_id) AND user_id IN (sqlc.arg(user_id_1), sqlc.arg(user_id_2))
)
SELECT COUNT(*) FROM CTE_teammates;

-- name: IsMember :one
SELECT EXISTS (
    SELECT * FROM team_members WHERE user_id = $1 AND team_id = $2
);