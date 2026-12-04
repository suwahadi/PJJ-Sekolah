-- name: ListThreads :many
SELECT t.*, u.full_name AS author_name, u.role AS author_role,
    (SELECT count(*) FROM discussion_posts p WHERE p.thread_id = t.id AND p.deleted_at IS NULL) AS post_count,
    COALESCE((SELECT max(p.created_at) FROM discussion_posts p WHERE p.thread_id = t.id AND p.deleted_at IS NULL), t.created_at)::timestamptz AS last_activity_at
FROM discussion_threads t
JOIN users u ON u.id = t.author_id
WHERE t.classroom_id = sqlc.arg(classroom_id) AND t.deleted_at IS NULL
  AND (sqlc.narg(pinned)::boolean IS NULL OR t.pinned = sqlc.narg(pinned))
  AND (sqlc.narg(after)::uuid IS NULL OR t.id < sqlc.narg(after))
ORDER BY t.id DESC
LIMIT sqlc.arg(row_limit);

-- name: GetThread :one
SELECT t.*, u.full_name AS author_name, u.role AS author_role,
    (SELECT count(*) FROM discussion_posts p WHERE p.thread_id = t.id AND p.deleted_at IS NULL) AS post_count,
    COALESCE((SELECT max(p.created_at) FROM discussion_posts p WHERE p.thread_id = t.id AND p.deleted_at IS NULL), t.created_at)::timestamptz AS last_activity_at
FROM discussion_threads t
JOIN users u ON u.id = t.author_id
WHERE t.id = $1 AND t.deleted_at IS NULL;

-- name: CreateThread :one
INSERT INTO discussion_threads (classroom_id, author_id, title, body, created_at)
VALUES ($1, $2, $3, $4, $5)
RETURNING id;

-- name: SetThreadPinned :one
UPDATE discussion_threads SET pinned = $2 WHERE id = $1 AND deleted_at IS NULL RETURNING id;

-- name: DeleteThread :one
UPDATE discussion_threads SET deleted_at = $2, deleted_by = $3 WHERE id = $1 AND deleted_at IS NULL RETURNING id;

-- name: ListPosts :many
SELECT p.*, u.full_name AS author_name, u.role AS author_role
FROM discussion_posts p
JOIN users u ON u.id = p.author_id
WHERE p.thread_id = sqlc.arg(thread_id) AND p.deleted_at IS NULL
  AND (sqlc.narg(pinned)::boolean IS NULL OR p.pinned = sqlc.narg(pinned))
  AND (sqlc.narg(after)::uuid IS NULL OR p.id > sqlc.narg(after))
ORDER BY p.id
LIMIT sqlc.arg(row_limit);

-- name: GetPost :one
SELECT p.*, u.full_name AS author_name, u.role AS author_role
FROM discussion_posts p
JOIN users u ON u.id = p.author_id
WHERE p.id = $1 AND p.deleted_at IS NULL;

-- name: CreatePost :one
INSERT INTO discussion_posts (thread_id, author_id, body, created_at)
VALUES ($1, $2, $3, $4)
RETURNING id;

-- name: SetPostPinned :one
UPDATE discussion_posts SET pinned = $2 WHERE id = $1 AND deleted_at IS NULL RETURNING id;

-- name: DeletePost :one
UPDATE discussion_posts SET deleted_at = $2, deleted_by = $3 WHERE id = $1 AND deleted_at IS NULL RETURNING id;
