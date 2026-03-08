-- name: CreateFeedFollow :one
WITH inserted_feed_follow AS (
    INSERT INTO feed_follows (
        id,
        feed_id,
        user_id,
        created_at,
        updated_at
    ) VALUES (
        $1, $2, $3, $4, $5
    )
    RETURNING *
) SELECT inserted_feed_follow.*, feeds.name AS feed_name, users.username AS user_name 
FROM inserted_feed_follow 
JOIN feeds ON inserted_feed_follow.feed_id = feeds.id 
JOIN users ON inserted_feed_follow.user_id = users.id;

-- name: GetFeedFollowsForUser :many
SELECT feed_follows.*, feeds.name AS feed_name, users.username AS user_name 
FROM feed_follows 
JOIN feeds ON feed_follows.feed_id = feeds.id 
JOIN users ON feed_follows.user_id = users.id
WHERE users.username = $1;

-- name: DeleteFeedFollow :exec
DELETE FROM feed_follows WHERE user_id = $1 AND feed_id = $2;