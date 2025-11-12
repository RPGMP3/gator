-- name: CreateFeedFollow :one
WITH inserted AS (
  INSERT INTO feed_follows (user_id, feed_id)
  VALUES ($1, $2)
  ON CONFLICT (user_id, feed_id) DO UPDATE
    SET updated_at = NOW()
  RETURNING *
)
SELECT
  inserted.*,
  u.name AS user_name,
  f.name AS feed_name
FROM inserted
JOIN users u ON u.id = inserted.user_id
JOIN feeds f ON f.id = inserted.feed_id;

-- name: GetFeedFollowsForUser :many
SELECT
  ff.*,
  u.name AS user_name,
  f.name AS feed_name
FROM feed_follows ff
JOIN users u ON u.id = ff.user_id
JOIN feeds f ON f.id = ff.feed_id
WHERE ff.user_id = $1
ORDER BY ff.created_at DESC;

-- name: DeleteFeedFollow :exec
DELETE FROM feed_follows
WHERE user_id = $1 AND feed_id = $2;

