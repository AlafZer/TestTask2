-- name: CreateTeam :execresult
INSERT INTO teams (
    name,
    created_by
)
VALUES (
    sqlc.arg(name),
    sqlc.arg(created_by)
);

-- name: IsAdmin :one
SELECT EXISTS (
    SELECT 1
    FROM teams
    WHERE created_by = sqlc.arg(user_id)
      AND id = sqlc.arg(team_id)
);
