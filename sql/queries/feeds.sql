-- name: CreateFeed :one
INSERT INTO feeds (name, url, user_id)
VALUES ($1, $2, $3)
RETURNING *;

-- name: ListFeedsWithUsers :many
SELECT
  f.id,
  f.created_at,
  f.updated_at,
  f.name,
  f.url,
  f.user_id,
  u.name AS user_name
FROM feeds f
JOIN users u ON u.id = f.user_id
ORDER BY f.created_at DESC;

-- name: GetFeedByURL :one
SELECT *
FROM feeds
WHERE url = $1;

-- name: MarkFeedFetched :exec
UPDATE feeds
SET last_fetched_at = NOW(),
    updated_at      = NOW()
WHERE id = $1;

-- name: GetNextFeedToFetch :one
SELECT *
FROM feeds
ORDER BY last_fetched_at NULLS FIRST, updated_at ASC, id ASC
LIMIT 1;

-- name: CreatePost :exec
INSERT INTO posts (title, url, description, published_at, feed_id)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (url) DO NOTHING;

-- name: GetPostsForUser :many
SELECT
  p.id, p.created_at, p.updated_at,
  p.title, p.url, p.description, p.published_at,
  f.name AS feed_name
FROM posts p
JOIN feeds f ON f.id = p.feed_id
JOIN feed_follows ff ON ff.feed_id = p.feed_id
WHERE ff.user_id = $1
ORDER BY COALESCE(p.published_at, p.created_at) DESC
LIMIT $2;

