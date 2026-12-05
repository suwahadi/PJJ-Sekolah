-- name: CreateFile :one
INSERT INTO files (object_key, original_name, extension, mime, size, sha256, owner_id, purpose, created_at, backend)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
RETURNING *;

-- name: GetFile :one
SELECT * FROM files WHERE id = $1;

-- name: ListFilesByIDs :many
SELECT * FROM files WHERE id = ANY(sqlc.arg(ids)::uuid[]);

-- name: MarkFilesAttached :execrows
UPDATE files
SET attached_at = coalesce(attached_at, sqlc.arg(attached_at)::timestamptz),
    last_claimed_at = sqlc.arg(attached_at)::timestamptz
WHERE id = ANY(sqlc.arg(ids)::uuid[]) AND purging_at IS NULL;

-- name: CountPendingFiles :one
SELECT count(*) FROM files
WHERE owner_id = $1 AND attached_at IS NULL AND purging_at IS NULL AND created_at >= sqlc.arg(since)::timestamptz;

-- name: MarkOrphanFilesPurging :many
UPDATE files SET purging_at = sqlc.arg(now)::timestamptz
WHERE id IN (
    SELECT f.id FROM files f
    WHERE f.attached_at IS NULL AND f.purging_at IS NULL AND f.created_at < sqlc.arg(before)::timestamptz
    ORDER BY f.created_at
    LIMIT sqlc.arg(batch)
    FOR UPDATE SKIP LOCKED
)
RETURNING *;

-- name: MarkDetachedFilesPurging :many
UPDATE files SET purging_at = sqlc.arg(now)::timestamptz
WHERE id IN (
    SELECT f.id FROM files f
    WHERE f.attached_at IS NOT NULL AND f.purging_at IS NULL AND f.last_claimed_at < sqlc.arg(before)::timestamptz
      AND NOT EXISTS (SELECT 1 FROM meeting_attachments x WHERE x.file_id = f.id)
      AND NOT EXISTS (SELECT 1 FROM assignment_attachments x WHERE x.file_id = f.id)
      AND NOT EXISTS (SELECT 1 FROM submission_files x WHERE x.file_id = f.id)
      AND NOT EXISTS (SELECT 1 FROM questions q WHERE q.media_file_id = f.id)
      AND NOT EXISTS (SELECT 1 FROM question_options o WHERE o.media_file_id = f.id)
      AND NOT EXISTS (SELECT 1 FROM attempt_items a WHERE a.file_ids @> ARRAY[f.id])
      AND NOT EXISTS (
          SELECT 1 FROM settings s
          WHERE s.key = ANY(sqlc.arg(file_setting_keys)::text[]) AND s.value = to_jsonb(f.id::text)
      )
    ORDER BY f.last_claimed_at
    LIMIT sqlc.arg(batch)
    FOR UPDATE SKIP LOCKED
)
RETURNING *;

-- name: ListStalePurgingFiles :many
SELECT * FROM files WHERE purging_at IS NOT NULL AND purging_at < $1 ORDER BY purging_at LIMIT $2;

-- name: DeletePurgingFile :execrows
DELETE FROM files WHERE id = $1 AND purging_at IS NOT NULL;

-- name: CountFilesOutsideBackend :one
SELECT count(*) FROM files WHERE backend <> $1 AND purging_at IS NULL;

-- name: ListFilesOutsideBackend :many
SELECT * FROM files
WHERE backend <> sqlc.arg(backend) AND purging_at IS NULL AND id > sqlc.arg(after)::uuid
ORDER BY id
LIMIT sqlc.arg(batch);

-- name: MoveFileBackend :execrows
UPDATE files SET backend = sqlc.arg(target)
WHERE id = sqlc.arg(id) AND backend = sqlc.arg(source) AND purging_at IS NULL;

-- name: ListLiveFiles :many
SELECT * FROM files
WHERE purging_at IS NULL AND id > sqlc.arg(after)::uuid
ORDER BY id
LIMIT sqlc.arg(batch);

-- name: AdoptFileBackend :execrows
UPDATE files SET backend = sqlc.arg(backend)
WHERE object_key = ANY(sqlc.arg(object_keys)::text[]);

-- name: ListFileKeysInBackend :many
SELECT object_key FROM files
WHERE backend = sqlc.arg(backend) AND object_key = ANY(sqlc.arg(object_keys)::text[]);
