-- name: InsertBackup :one
INSERT INTO backups (kind, status, include_files, scheduled_for, requested_by, created_at)
VALUES ($1, 'pending', $2, $3, $4, $5)
ON CONFLICT (scheduled_for) DO NOTHING
RETURNING *;

-- name: GetBackup :one
SELECT * FROM backups WHERE id = $1;

-- name: ListBackups :many
SELECT * FROM backups
WHERE sqlc.narg(after)::uuid IS NULL OR id < sqlc.narg(after)::uuid
ORDER BY id DESC
LIMIT sqlc.arg(row_limit);

-- name: StartBackup :one
UPDATE backups SET status = 'running', started_at = $2, error_code = NULL
WHERE id = $1 AND status = 'pending'
RETURNING *;

-- name: FinishBackup :one
UPDATE backups SET status = 'succeeded', file_name = $2, size_bytes = $3, checksum = $4, object_count = $5,
    schema_version = $6, app_version = $7, finished_at = $8
WHERE id = $1
RETURNING *;

-- name: FailBackup :exec
UPDATE backups SET status = 'failed', error_code = $2, finished_at = $3 WHERE id = $1;

-- name: MarkBackupDownloaded :exec
UPDATE backups SET downloaded_at = $2 WHERE id = $1;

-- name: ExpiredBackups :many
SELECT * FROM backups WHERE status = 'succeeded' AND restore_status IS DISTINCT FROM 'running'
ORDER BY created_at DESC, id DESC
OFFSET sqlc.arg(keep)::int;

-- name: FirstSucceededBackupAt :one
SELECT created_at FROM backups WHERE status = 'succeeded' ORDER BY created_at LIMIT 1;

-- name: FailStaleBackups :execrows
UPDATE backups SET status = 'failed', error_code = sqlc.arg(error_code)::text, finished_at = sqlc.arg(now)::timestamptz
WHERE status = 'running' AND (started_at IS NULL OR started_at < sqlc.arg(before)::timestamptz);

-- name: RunningBackupIDs :many
SELECT id FROM backups WHERE status = 'running';

-- name: DeleteFailedBackupsBefore :execrows
DELETE FROM backups WHERE status = 'failed' AND created_at < sqlc.arg(before)::timestamptz;

-- name: DeleteBackup :exec
DELETE FROM backups WHERE id = $1;

-- name: LatestBackup :one
SELECT * FROM backups ORDER BY created_at DESC, id DESC LIMIT 1;

-- name: LatestSucceededBackup :one
SELECT * FROM backups WHERE status = 'succeeded' ORDER BY created_at DESC, id DESC LIMIT 1;

-- name: LastBackupDownload :one
SELECT downloaded_at FROM backups WHERE downloaded_at IS NOT NULL ORDER BY downloaded_at DESC LIMIT 1;

-- name: ActiveBackupWork :one
SELECT EXISTS (SELECT 1 FROM backups WHERE status IN ('pending', 'running') OR restore_status IN ('pending', 'running'));

-- name: RequestRestore :one
UPDATE backups SET restore_status = 'pending', restore_requested_by = $2, restore_requested_at = $3,
    restore_finished_at = NULL, restore_error = NULL
WHERE id = $1 AND status = 'succeeded'
RETURNING *;

-- name: SetRestoreStatus :exec
UPDATE backups SET restore_status = $2, restore_error = $3, restore_finished_at = $4 WHERE id = $1;

-- name: AllBackups :many
SELECT * FROM backups ORDER BY id;

-- name: DeleteAllBackups :exec
DELETE FROM backups;

-- name: InsertBackupRow :exec
INSERT INTO backups (id, kind, status, include_files, scheduled_for, requested_by, file_name, size_bytes, checksum,
    object_count, schema_version, app_version, error_code, created_at, started_at, finished_at, downloaded_at,
    restore_status, restore_requested_by, restore_requested_at, restore_finished_at, restore_error)
SELECT sqlc.arg(id)::uuid, sqlc.arg(kind)::text, sqlc.arg(status)::text, sqlc.arg(include_files)::boolean,
    sqlc.narg(scheduled_for)::timestamptz, u.id, sqlc.narg(file_name)::text, sqlc.narg(size_bytes)::bigint,
    sqlc.narg(checksum)::text, sqlc.narg(object_count)::integer, sqlc.narg(schema_version)::bigint,
    sqlc.narg(app_version)::text, sqlc.narg(error_code)::text, sqlc.arg(created_at)::timestamptz,
    sqlc.narg(started_at)::timestamptz, sqlc.narg(finished_at)::timestamptz, sqlc.narg(downloaded_at)::timestamptz,
    sqlc.narg(restore_status)::text, r.id, sqlc.narg(restore_requested_at)::timestamptz,
    sqlc.narg(restore_finished_at)::timestamptz, sqlc.narg(restore_error)::text
FROM (SELECT 1) AS one
LEFT JOIN users u ON u.id = sqlc.narg(requested_by)::uuid
LEFT JOIN users r ON r.id = sqlc.narg(restore_requested_by)::uuid;

-- name: RunningAttempts :one
SELECT count(*) FROM quiz_attempts WHERE status IN ('in_progress', 'locked');

-- name: DatabaseSize :one
SELECT pg_database_size(current_database())::bigint;
