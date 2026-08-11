-- name: ListScenarios :many
SELECT *, count(*) OVER() AS total_count
FROM scenario
WHERE (sqlc.narg('project_id')::uuid IS NULL OR project_id = sqlc.narg('project_id'))
ORDER BY created_at DESC
LIMIT sqlc.arg('limit') OFFSET sqlc.arg('offset');

-- name: UpdateScenario :one
UPDATE scenario SET
    name = COALESCE(sqlc.narg('name')::text, name),
    url = COALESCE(sqlc.narg('url')::text, url),
    updated_at = now()
WHERE id = sqlc.arg('id') AND status = 'draft'
RETURNING id, project_id, name, url, status, created_at, updated_at;
