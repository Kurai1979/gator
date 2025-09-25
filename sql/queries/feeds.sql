-- name: CreateFeed :one
INSERT INTO feeds (user_id, name, url, created_at, updated_at)
VALUES ($1,
        $2,
        $3,
        $4,
        $5)
RETURNING *;

-- name: ListFeeds :many
SELECT users.name As Username, feeds.name, feeds.url
FROM feeds
         INNER JOIN users on user_id = users.id;


-- name: CreateFeedFollow :many
WITH inserted_feed_follow AS (
    INSERT INTO feed_follows (user_id, feed_id, created_at, updated_at)
        VALUES ($1, $2, $3, $4)
        RETURNING *)
SELECT inserted_feed_follow.*, feeds.name as feed_name, users.name as user_name
FROM inserted_feed_follow
         INNER JOIN users ON inserted_feed_follow.user_id = users.id
         INNER JOIN feeds ON inserted_feed_follow.feed_id = feeds.id;

-- name: GetFeedByUrl :one
SELECT feeds.id, feeds.name, feeds.user_id, feeds.url
FROM feeds
WHERE url = $1;

-- name: GetFeedFollowsForUser :many
SELECT feeds.name as feed_name, users.name as user_name
FROM feed_follows
         INNER JOIN users ON feed_follows.user_id = users.id
         INNER JOIN feeds ON feed_follows.feed_id = feeds.id
WHERE users.name = $1;