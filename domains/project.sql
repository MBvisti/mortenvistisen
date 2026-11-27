-- name: GetProject :one
SELECT * FROM projects WHERE id = $1;

-- name: GetProjectForUpdate :one
SELECT * FROM projects WHERE id = $1 FOR UPDATE;

-- name: GetPublishedProjectBySlug :one
SELECT * FROM projects WHERE slug = $1 AND published AND started_at IS NOT NULL;

-- name: CreateProject :one
INSERT INTO projects (created_at, updated_at, published, title, slug, started_at, status, description, meta_title, meta_description, image_link, meta_image_link, content, project_url)
VALUES ($1, $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
RETURNING *;

-- name: UpdateProject :one
UPDATE projects SET updated_at=$2, published=$3, title=$4, slug=$5, started_at=$6, status=$7, description=$8, meta_title=$9, meta_description=$10, image_link=$11, meta_image_link=$12, content=$13, project_url=$14
WHERE id=$1 RETURNING *;

-- name: DeleteProject :exec
DELETE FROM projects WHERE id=$1;

-- name: CountProjects :one
SELECT count(*) FROM projects;

-- name: CountPublishedProjects :one
SELECT count(*) FROM projects WHERE published AND started_at IS NOT NULL;

-- name: ListProjects :many
SELECT * FROM projects LIMIT $1::bigint OFFSET $2::bigint;

-- name: ListPublishedProjects :many
SELECT * FROM projects WHERE published AND started_at IS NOT NULL ORDER BY started_at DESC LIMIT $1::bigint OFFSET $2::bigint;

-- name: LatestPublishedProjects :many
SELECT * FROM projects WHERE published AND started_at IS NOT NULL ORDER BY started_at DESC LIMIT NULLIF($1::integer, 0);
