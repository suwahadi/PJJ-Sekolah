-- name: InsertAuditLog :exec
INSERT INTO audit_logs (created_at, actor_id, actor_role, action, entity, entity_id, before, after, reason, ip, user_agent)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11);

-- name: ListAuditLogs :many
SELECT a.id, a.created_at, a.actor_id, a.actor_role, a.action, a.entity, a.entity_id, a.before, a.after,
       a.reason, a.ip, a.user_agent, u.full_name AS actor_name
FROM audit_logs a
LEFT JOIN users u ON u.id = a.actor_id
WHERE (sqlc.narg(actor_id)::uuid IS NULL OR a.actor_id = sqlc.narg(actor_id))
  AND (sqlc.narg(entity)::text IS NULL OR a.entity = sqlc.narg(entity))
  AND (sqlc.narg(entity_id)::text IS NULL OR a.entity_id = sqlc.narg(entity_id))
  AND (sqlc.narg(action)::text IS NULL OR a.action = sqlc.narg(action))
  AND (sqlc.narg(from_time)::timestamptz IS NULL OR a.created_at >= sqlc.narg(from_time))
  AND (sqlc.narg(to_time)::timestamptz IS NULL OR a.created_at < sqlc.narg(to_time))
  AND (sqlc.narg(cursor)::uuid IS NULL OR a.id < sqlc.narg(cursor))
ORDER BY a.id DESC
LIMIT sqlc.arg(row_limit);

-- name: EnsureAuditPartition :exec
SELECT ensure_audit_partition(sqlc.arg(month_start)::date);

-- name: DropAuditPartitionsBefore :one
SELECT drop_audit_partitions_before(sqlc.arg(cutoff)::timestamptz)::bigint;

-- name: DeleteAuditLogsBefore :execrows
DELETE FROM audit_logs WHERE created_at < $1;
