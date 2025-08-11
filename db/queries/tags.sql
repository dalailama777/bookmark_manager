-- name: CreateTag :one
INSERT INTO tags (
  name
) VALUES (
  $1
) ON CONFLICT (name) DO UPDATE SET name = $1
RETURNING *;

-- name: GetTagByName :one
SELECT * FROM tags
WHERE name = $1
LIMIT 1;

-- name: AddTagToBookmark :exec
INSERT INTO bookmark_tags (
  bookmark_id,
  tag_id
) VALUES (
  $1, $2
);

-- name: GetTagsForBookmark :many
SELECT t.* FROM tags t
JOIN bookmark_tags bt ON t.id = bt.tag_id
WHERE bt.bookmark_id = $1;

-- name: RemoveTagFromBookmark :exec
DELETE FROM bookmark_tags
WHERE bookmark_id = $1 AND tag_id = $2;
