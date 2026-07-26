package db

const jobSelectColumns = `j.id, j.workflow, j.status, j.arguments, j.logs, j.started_at, j.finished_at,
	j.started_by_user_id, u.username`

const jobFromClause = `FROM jobs j INNER JOIN users u ON j.started_by_user_id = u.id`
