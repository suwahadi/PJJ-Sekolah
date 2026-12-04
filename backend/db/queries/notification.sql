-- name: InsertNotifications :many
INSERT INTO notifications (user_id, type, entity_id, classroom_id, params, dedupe_key, created_at)
SELECT recipient, sqlc.arg(type), sqlc.arg(entity_id), sqlc.narg(classroom_id), sqlc.arg(params), sqlc.arg(dedupe_key), sqlc.arg(created_at)
FROM unnest(sqlc.arg(user_ids)::uuid[]) AS recipient
ON CONFLICT (user_id, dedupe_key) DO NOTHING
RETURNING id, user_id;

-- name: ListNotifications :many
SELECT * FROM notifications
WHERE user_id = sqlc.arg(user_id)
  AND (NOT sqlc.arg(unread_only)::boolean OR read_at IS NULL)
  AND (sqlc.narg(after)::uuid IS NULL OR id < sqlc.narg(after))
ORDER BY id DESC
LIMIT sqlc.arg(row_limit);

-- name: GetNotification :one
SELECT * FROM notifications WHERE id = $1;

-- name: CountUnreadNotifications :one
SELECT count(*) FROM notifications WHERE user_id = $1 AND read_at IS NULL;

-- name: MarkNotificationsRead :execrows
UPDATE notifications SET read_at = sqlc.arg(read_at)
WHERE user_id = sqlc.arg(user_id) AND read_at IS NULL AND id = ANY (sqlc.arg(ids)::uuid[]);

-- name: MarkAllNotificationsRead :execrows
UPDATE notifications SET read_at = sqlc.arg(read_at)
WHERE user_id = sqlc.arg(user_id) AND read_at IS NULL;

-- name: DeleteNotificationsBefore :execrows
DELETE FROM notifications WHERE created_at < $1;

-- name: UpsertPushSubscription :one
INSERT INTO push_subscriptions (user_id, endpoint, p256dh, auth, user_agent, created_at)
VALUES ($1, $2, $3, $4, $5, $6)
ON CONFLICT (endpoint) DO UPDATE
SET user_id = EXCLUDED.user_id, p256dh = EXCLUDED.p256dh, auth = EXCLUDED.auth,
    user_agent = EXCLUDED.user_agent, failure_count = 0
RETURNING *;

-- name: ListPushSubscriptions :many
SELECT * FROM push_subscriptions WHERE user_id = $1 ORDER BY id;

-- name: DeletePushSubscription :execrows
DELETE FROM push_subscriptions WHERE id = $1 AND user_id = $2;

-- name: DropPushSubscription :exec
DELETE FROM push_subscriptions WHERE id = $1;

-- name: MarkPushSuccess :exec
UPDATE push_subscriptions SET failure_count = 0, last_success_at = $2 WHERE id = $1;

-- name: MarkPushFailure :one
UPDATE push_subscriptions SET failure_count = failure_count + 1 WHERE id = $1 RETURNING failure_count;

-- name: GetMutedEvents :one
SELECT muted_events FROM notification_preferences WHERE user_id = $1;

-- name: SetMutedEvents :exec
INSERT INTO notification_preferences (user_id, muted_events, updated_at) VALUES ($1, $2, $3)
ON CONFLICT (user_id) DO UPDATE SET muted_events = EXCLUDED.muted_events, updated_at = EXCLUDED.updated_at;

-- name: ListDigestRecipients :many
SELECT u.id, u.full_name, u.email::text AS email, count(n.id) AS unread_count
FROM users u
JOIN notifications n ON n.user_id = u.id AND n.read_at IS NULL AND n.created_at >= sqlc.arg(since)
WHERE u.is_active AND u.deleted_at IS NULL AND u.email IS NOT NULL AND u.email <> ''
GROUP BY u.id
ORDER BY u.id;

-- name: ListDigestItems :many
SELECT * FROM notifications
WHERE user_id = sqlc.arg(user_id) AND read_at IS NULL AND created_at >= sqlc.arg(since)
ORDER BY id DESC
LIMIT sqlc.arg(row_limit);
