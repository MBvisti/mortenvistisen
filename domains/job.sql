-- name: CountJobs :one
SELECT count(*)
FROM river_job
WHERE ($1::text = '' OR state::text = $1)
  AND ($2::text = '' OR kind ILIKE '%' || $2 || '%' OR queue ILIKE '%' || $2 || '%' OR id::text = $2);

-- name: ListJobs :many
SELECT id, state::text AS state, attempt, max_attempts, attempted_at,
       finalized_at, created_at, scheduled_at, priority, kind, queue
FROM river_job
WHERE ($1::text = '' OR state::text = $1)
  AND ($2::text = '' OR kind ILIKE '%' || $2 || '%' OR queue ILIKE '%' || $2 || '%' OR id::text = $2)
ORDER BY created_at DESC, id DESC
LIMIT $3::bigint OFFSET $4::bigint;

-- name: CountJobsByState :many
SELECT state::text AS state, count(*) AS count
FROM river_job
GROUP BY state;
