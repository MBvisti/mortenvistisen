-- name: GetArticle :one
SELECT id, created_at, updated_at, first_published_at, published, title, excerpt, meta_title, meta_description, slug, image_link, read_time, content, meta_image_link FROM articles WHERE id=$1;

-- name: GetArticleForUpdate :one
SELECT id, created_at, updated_at, first_published_at, published, title, excerpt, meta_title, meta_description, slug, image_link, read_time, content, meta_image_link FROM articles WHERE id=$1 FOR UPDATE;

-- name: GetArticleForUpdateBySlug :one
SELECT id, created_at, updated_at, first_published_at, published, title, excerpt, meta_title, meta_description, slug, image_link, read_time, content, meta_image_link FROM articles WHERE slug=$1 FOR UPDATE;

-- name: CreateArticle :one
INSERT INTO articles (created_at,updated_at,first_published_at,published,title,excerpt,meta_title,meta_description,slug,image_link,read_time,content,meta_image_link) VALUES ($1,$1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12) RETURNING *;

-- name: UpdateArticle :one
UPDATE articles SET updated_at=$2,first_published_at=$3,published=$4,title=$5,excerpt=$6,meta_title=$7,meta_description=$8,slug=$9,image_link=$10,read_time=$11,content=$12,meta_image_link=$13 WHERE id=$1 RETURNING *;

-- name: DeleteArticle :exec
DELETE FROM articles WHERE id=$1;

-- name: ListVerifiedArticleSubscribers :many
SELECT id,email FROM subscribers WHERE is_verified=TRUE AND subscribed_at IS NOT NULL AND email IS NOT NULL AND email<>'' ORDER BY id ASC;

-- name: GetPublishedArticleBySlug :one
SELECT id, created_at, updated_at, first_published_at, published, title, excerpt, meta_title, meta_description, slug, image_link, read_time, content, meta_image_link FROM articles WHERE slug=$1 AND published AND first_published_at IS NOT NULL;

-- name: ListLatestPublishedArticles :many
SELECT id, created_at, updated_at, first_published_at, published, title, excerpt, meta_title, meta_description, slug, image_link, read_time, content, meta_image_link FROM articles WHERE published AND first_published_at IS NOT NULL ORDER BY first_published_at DESC, id DESC LIMIT NULLIF(($1::bigint)::integer, 0);

-- name: ListPublishedArticleNeighbors :many
WITH ranked AS (
 SELECT id, created_at, updated_at, first_published_at, published, title, excerpt, meta_title, meta_description, slug, image_link, read_time, content, meta_image_link, row_number() OVER (ORDER BY first_published_at DESC, id DESC) AS position
 FROM articles WHERE published AND first_published_at IS NOT NULL
)
SELECT id, created_at, updated_at, first_published_at, published, title, excerpt, meta_title, meta_description, slug, image_link, read_time, content, meta_image_link FROM ranked
WHERE id <> $1
ORDER BY abs(position - (SELECT position FROM ranked WHERE id = $1)), position
LIMIT 3;

-- name: CountPrecedingPublishedArticles :one
SELECT count(*) FROM articles WHERE published AND first_published_at IS NOT NULL AND (first_published_at > $1 OR (first_published_at = $1 AND id > $2));

-- name: CountPublishedArticles :one
SELECT count(*) FROM articles WHERE published AND first_published_at IS NOT NULL;

-- name: ListPublishedArticlesPage :many
SELECT id, created_at, updated_at, first_published_at, published, title, excerpt, meta_title, meta_description, slug, image_link, read_time, content, meta_image_link FROM articles WHERE published AND first_published_at IS NOT NULL ORDER BY first_published_at DESC, id DESC LIMIT $1::bigint OFFSET $2::bigint;

-- name: CountArticles :one
SELECT count(*) FROM articles;

-- name: CountArticlesByPublication :one
SELECT count(*) FROM articles WHERE published=$1;

-- name: ListArticlesPage :many
SELECT id, created_at, updated_at, first_published_at, published, title, excerpt, meta_title, meta_description, slug, image_link, read_time, content, meta_image_link FROM articles ORDER BY updated_at DESC, id DESC LIMIT $1::bigint OFFSET $2::bigint;

-- name: ListArticlesByPublicationPage :many
SELECT id, created_at, updated_at, first_published_at, published, title, excerpt, meta_title, meta_description, slug, image_link, read_time, content, meta_image_link FROM articles WHERE published=$1 ORDER BY updated_at DESC, id DESC LIMIT $2::bigint OFFSET $3::bigint;
