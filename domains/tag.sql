-- name: GetTag :one
SELECT id,created_at,updated_at,title FROM tags WHERE id=$1;

-- name: GetTagByTitle :one
SELECT id,created_at,updated_at,title FROM tags WHERE lower(btrim(title))=lower(btrim($1));

-- name: ListTagsByIDs :many
SELECT id,created_at,updated_at,title FROM tags WHERE id=ANY($1::int[]) ORDER BY lower(title);

-- name: CreateTag :one
INSERT INTO tags (created_at,updated_at,title) VALUES ($1,$1,$2) RETURNING id,created_at,updated_at,title;

-- name: UpdateTag :one
UPDATE tags SET updated_at=$2,title=$3 WHERE id=$1 RETURNING id,created_at,updated_at,title;

-- name: DeleteTag :exec
DELETE FROM tags WHERE id=$1;

-- name: DeleteOtherArticleTags :exec
DELETE FROM article_tag_connections WHERE article_id=$1 AND NOT (tag_id=ANY($2::int[]));

-- name: InsertArticleTag :exec
INSERT INTO article_tag_connections (article_id,tag_id) VALUES ($1,$2) ON CONFLICT (article_id,tag_id) DO NOTHING;

-- name: CountTags :one
SELECT count(*) FROM tags;

-- name: ListTagsWithUsagePage :many
SELECT t.id,t.created_at,t.updated_at,t.title,count(c.id) AS article_count FROM tags t LEFT JOIN article_tag_connections c ON c.tag_id=t.id GROUP BY t.id ORDER BY lower(t.title) LIMIT $1::bigint OFFSET $2::bigint;

-- name: ListTagsForArticle :many
SELECT t.id, t.created_at, t.updated_at, t.title FROM tags t JOIN article_tag_connections c ON c.tag_id=t.id WHERE c.article_id=$1 ORDER BY lower(t.title) ASC;

-- name: ListTags :many
SELECT id, created_at, updated_at, title FROM tags ORDER BY lower(title) ASC;
