-- name: GetFeedsByUser :many
SELECT * FROM feeds WHERE user_id = $1;