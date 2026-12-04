-- name: CreateFile :one
INSERT INTO files (object_key, original_name, extension, mime, size, sha256, owner_id, purpose)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING *;

-- name: GetFile :one
SELECT * FROM files WHERE id = $1;

-- name: ListFilesByIDs :many
SELECT * FROM files WHERE id = ANY(sqlc.arg(ids)::uuid[]);

-- name: MarkFilesAttached :execrows
UPDATE files SET attached_at = coalesce(attached_at, sqlc.arg(attached_at)::timestamptz)
WHERE id = ANY(sqlc.arg(ids)::uuid[]);

-- name: ListOrphanFiles :many
SELECT * FROM files WHERE attached_at IS NULL AND created_at < $1 ORDER BY created_at LIMIT $2;

-- name: DeleteFile :execrows
DELETE FROM files WHERE id = $1;
