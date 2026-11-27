-- name: GetNewsletter :one
SELECT * FROM newsletters WHERE id=$1;

-- name: GetNewsletterForUpdate :one
SELECT * FROM newsletters WHERE id=$1 FOR UPDATE;

-- name: GetPublishedNewsletterBySlug :one
SELECT * FROM newsletters WHERE slug=$1 AND is_published=TRUE AND released_at IS NOT NULL;

-- name: CreateNewsletter :one
INSERT INTO newsletters (created_at, updated_at, title, slug, meta_title, meta_description, is_published, released_at, content, image_link, meta_image_link)
VALUES ($1, $1, $2, $3, $4, $5, $6, $7, $8, $9, $10) RETURNING *;

-- name: UpdateNewsletter :one
UPDATE newsletters SET updated_at=$1, title=$2, slug=$3, meta_title=$4, meta_description=$5, is_published=$6, released_at=$7, content=$8, image_link=$9, meta_image_link=$10
WHERE id=$11 RETURNING *;

-- name: DeleteNewsletter :exec
DELETE FROM newsletters WHERE id=$1;

-- name: CountNewsletters :one
SELECT count(*) FROM newsletters;

-- name: CountPublishedNewsletters :one
SELECT count(*) FROM newsletters WHERE is_published=TRUE AND released_at IS NOT NULL;

-- name: ListNewsletters :many
SELECT * FROM newsletters ORDER BY updated_at DESC, id DESC LIMIT $1::bigint OFFSET $2::bigint;

-- name: ListPublishedNewsletters :many
SELECT * FROM newsletters WHERE is_published=TRUE AND released_at IS NOT NULL ORDER BY released_at DESC LIMIT $1::bigint OFFSET $2::bigint;

-- name: LatestPublishedNewsletters :many
SELECT * FROM newsletters WHERE is_published=TRUE AND released_at IS NOT NULL ORDER BY released_at DESC LIMIT NULLIF($1::integer, 0);
