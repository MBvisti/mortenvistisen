-- name: GetSubscriber :one
SELECT * FROM subscribers WHERE id = $1;

-- name: GetSubscriberForUpdate :one
SELECT * FROM subscribers WHERE id = $1 FOR UPDATE;

-- name: CreateSubscriber :one
INSERT INTO subscribers (created_at, updated_at, email, subscribed_at, referer, is_verified)
VALUES ($1, $1, $2, $3, $4, $5)
RETURNING *;

-- name: UpdateSubscriber :one
UPDATE subscribers SET updated_at = $2, email = $3, subscribed_at = $4, referer = $5, is_verified = $6
WHERE id = $1 RETURNING *;

-- name: UpsertSubscriber :one
INSERT INTO subscribers (created_at, updated_at, email, subscribed_at, referer, is_verified)
VALUES ($1, $1, $2, $3, $4, FALSE)
ON CONFLICT (email) WHERE email IS NOT NULL DO UPDATE
SET updated_at = excluded.updated_at, subscribed_at = excluded.subscribed_at, referer = excluded.referer
RETURNING *;

-- name: DeleteSubscribers :execrows
DELETE FROM subscribers WHERE id = ANY($1::int4[]);

-- name: ListVerifiedSubscribers :many
SELECT * FROM subscribers WHERE is_verified = TRUE AND subscribed_at IS NOT NULL AND email IS NOT NULL AND email <> ''
ORDER BY id ASC;

-- name: CountSubscribers :one
SELECT count(*) FROM subscribers;

-- name: ListSubscribers :many
SELECT * FROM subscribers ORDER BY updated_at DESC, id DESC LIMIT $1 OFFSET $2;
