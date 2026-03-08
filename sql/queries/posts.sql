-- name: CreatePost :one
INSERT INTO posts (id, title, url, description, feed_id, published_at, created_at, updated_at)
VALUES (
    $1,
    $2,
    $3,
    $4,
    $5,
    $6,
    NOW(),
    NOW()
)
RETURNING *;

-- name: GetPostsForUser :many
SELECT posts.* FROM posts 
JOIN feed_follows ON posts.feed_id = feed_follows.feed_id WHERE feed_follows.user_id = $1 
ORDER BY published_at DESC;

-- name: BrowsePosts :many
SELECT * FROM posts 
LIMIT $1;