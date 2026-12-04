-- name: ListAnnouncementFeed :many
SELECT a.*, u.full_name AS author_name
FROM announcements a
JOIN users u ON u.id = a.created_by
WHERE a.visible_from <= sqlc.arg(now)
  AND (a.visible_until IS NULL OR a.visible_until > sqlc.arg(now))
  AND (sqlc.narg(pinned)::boolean IS NULL OR a.pinned = sqlc.narg(pinned))
  AND (sqlc.narg(after)::uuid IS NULL OR a.id < sqlc.narg(after))
  AND (
    sqlc.arg(everything)::boolean
    OR a.created_by = sqlc.arg(viewer_id)
    OR a.audience = 'all'
    OR a.audience = sqlc.arg(role_audience)::text
    OR (a.audience = 'classes' AND EXISTS (
        SELECT 1 FROM announcement_targets t
        WHERE t.announcement_id = a.id AND t.class_id = ANY (sqlc.arg(class_ids)::uuid[])))
    OR (a.audience = 'classrooms' AND EXISTS (
        SELECT 1 FROM announcement_targets t
        WHERE t.announcement_id = a.id AND t.classroom_id = ANY (sqlc.arg(classroom_ids)::uuid[])))
  )
ORDER BY a.id DESC
LIMIT sqlc.arg(row_limit);

-- name: ListManagedAnnouncements :many
SELECT a.*, u.full_name AS author_name
FROM announcements a
JOIN users u ON u.id = a.created_by
WHERE (sqlc.narg(author_id)::uuid IS NULL OR a.created_by = sqlc.narg(author_id))
  AND (sqlc.narg(pinned)::boolean IS NULL OR a.pinned = sqlc.narg(pinned))
  AND (sqlc.narg(after)::uuid IS NULL OR a.id < sqlc.narg(after))
ORDER BY a.id DESC
LIMIT sqlc.arg(row_limit);

-- name: GetAnnouncement :one
SELECT a.*, u.full_name AS author_name
FROM announcements a
JOIN users u ON u.id = a.created_by
WHERE a.id = $1;

-- name: CreateAnnouncement :one
INSERT INTO announcements (title, body, audience, pinned, visible_from, visible_until, created_by)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING id;

-- name: UpdateAnnouncement :one
UPDATE announcements
SET title = $2, body = $3, audience = $4, pinned = $5, visible_from = $6, visible_until = $7, updated_at = now()
WHERE id = $1
RETURNING id;

-- name: DeleteAnnouncement :one
DELETE FROM announcements WHERE id = $1 RETURNING id;

-- name: ClearAnnouncementTargets :exec
DELETE FROM announcement_targets WHERE announcement_id = $1;

-- name: AddAnnouncementTarget :exec
INSERT INTO announcement_targets (announcement_id, class_id, classroom_id) VALUES ($1, $2, $3);

-- name: ListAnnouncementTargets :many
SELECT t.announcement_id, t.class_id, t.classroom_id,
    COALESCE(c.name, rc.name, '')::text AS class_name,
    s.name AS subject_name
FROM announcement_targets t
LEFT JOIN classes c ON c.id = t.class_id
LEFT JOIN classrooms r ON r.id = t.classroom_id
LEFT JOIN classes rc ON rc.id = r.class_id
LEFT JOIN subjects s ON s.id = r.subject_id
WHERE t.announcement_id = ANY (sqlc.arg(ids)::uuid[])
ORDER BY class_name, subject_name;
