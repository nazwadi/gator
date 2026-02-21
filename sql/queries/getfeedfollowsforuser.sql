-- name: GetFeedFollowsForUser :many
SELECT ff.*, f.name as feed_name, u.name as user_name
FROM feed_follows as ff
INNER JOIN feeds as f ON ff.feed_id = f.id
INNER JOIN users as u ON ff.user_id = u.id
WHERE ff.user_id = $1;