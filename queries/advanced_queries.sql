SELECT
    t.id AS team_id,
    t.name AS team_name,
    COUNT(DISTINCT u.id) AS members_count,
    COUNT(DISTINCT CASE
                       WHEN tk.status = 'DONE'
                           AND tk.updated_at >= NOW() - INTERVAL '7 days'
          THEN tk.id
          END) AS done_tasks_last_7_days
FROM teams AS t
         LEFT JOIN team_members AS tm
                   ON tm.team_id = t.id
         LEFT JOIN users AS u
                   ON u.id = tm.user_id
         LEFT JOIN tasks AS tk
                   ON tk.team_id = t.id
GROUP BY
    t.id,
    t.name
ORDER BY
    t.id ASC;

WITH user_task_counts AS (
    SELECT
        t.id AS team_id,
        t.name AS team_name,
        u.id AS user_id,
        u.name AS user_name,
        COUNT(tk.id) AS created_tasks_count
    FROM teams AS t
             JOIN tasks AS tk
                  ON tk.team_id = t.id
                      AND tk.created_at >= NOW() - INTERVAL '1 month'
    JOIN users AS u
ON u.id = tk.created_by
GROUP BY
    t.id,
    t.name,
    u.id,
    u.name
    ),
    ranked_users AS (
SELECT
    utc.team_id,
    utc.team_name,
    utc.user_id,
    utc.user_name,
    utc.created_tasks_count,
    ROW_NUMBER() OVER (
    PARTITION BY utc.team_id
    ORDER BY utc.created_tasks_count DESC, utc.user_id ASC
    ) AS user_rank
FROM user_task_counts AS utc
    )
SELECT
    team_id,
    team_name,
    user_id,
    user_name,
    created_tasks_count,
    user_rank
FROM ranked_users
WHERE user_rank <= 3
ORDER BY
    team_id ASC,
    user_rank ASC;

SELECT
    tk.id AS task_id,
    tk.name AS task_name,
    tk.team_id,
    t.name AS team_name,
    tk.assignee_id,
    u.email AS assignee_email,
    u.name AS assignee_name,
    tk.status,
    tk.created_at,
    tk.updated_at
FROM tasks AS tk
         JOIN teams AS t
              ON t.id = tk.team_id
         JOIN users AS u
              ON u.id = tk.assignee_id
WHERE NOT EXISTS (
    SELECT 1
    FROM team_members AS tm
    WHERE tm.team_id = tk.team_id
      AND tm.user_id = tk.assignee_id
)
ORDER BY
    tk.id ASC;
