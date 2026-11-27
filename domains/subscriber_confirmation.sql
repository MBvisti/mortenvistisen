-- name: LockSubscriberConfirmationScope :exec
SELECT pg_advisory_xact_lock(hashtext($1));

-- name: DeleteSubscriberConfirmations :exec
DELETE FROM tokens WHERE scope = $1 AND meta_data @> $2::jsonb;

-- name: SubscriberConfirmationHashExists :one
SELECT EXISTS(SELECT 1 FROM tokens WHERE scope = $1 AND hash = $2);

-- name: CreateSubscriberConfirmation :exec
INSERT INTO tokens (id, created_at, updated_at, scope, expires_at, hash, meta_data)
VALUES ($1, $2, $2, $3, $4, $5, $6);

-- name: GetSubscriberConfirmation :one
SELECT id, expires_at, meta_data FROM tokens WHERE scope = $1 AND hash = $2 LIMIT 1;

-- name: LockSubscriberConfirmation :one
SELECT expires_at FROM tokens WHERE id = $1 FOR UPDATE;
