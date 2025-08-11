-- name: CreateBookmark :one
INSERT INTO bookmarks (
  user_id,
  url,
  title,
  notes
) VALUES (
  $1, $2, $3, $4
) RETURNING *;

-- name: GetBookmark :one
SELECT * FROM bookmarks
WHERE id = $1 AND user_id = $2
LIMIT 1;

-- name: ListBookmarks :many
SELECT * FROM bookmarks
WHERE user_id = $1
ORDER BY created_at DESC;

-- name: UpdateBookmark :one
UPDATE bookmarks
SET
  url = $2,
  title = $3,
  notes = $4,
  updated_at = now()
WHERE id = $1 AND user_id = $5
RETURNING *;

-- name: DeleteBookmark :exec
DELETE FROM bookmarks
WHERE id = $1 AND user_id = $2;
