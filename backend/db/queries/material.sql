-- name: ListMeetings :many
SELECT m.*,
    (SELECT count(*) FROM material_views v WHERE v.meeting_id = m.id)::int AS view_count,
    EXISTS (SELECT 1 FROM material_views v WHERE v.meeting_id = m.id AND v.student_id = sqlc.narg(viewer_id)) AS viewed
FROM meetings m
WHERE m.classroom_id = sqlc.arg(classroom_id)
  AND (NOT sqlc.arg(published_only)::boolean OR (m.status = 'published' AND m.publish_at <= sqlc.arg(now)::timestamptz))
ORDER BY m.number;

-- name: GetMeeting :one
SELECT * FROM meetings WHERE id = $1;

-- name: NextMeetingNumber :one
SELECT (coalesce(max(number), 0) + 1)::int FROM meetings WHERE classroom_id = $1;

-- name: CreateMeeting :one
INSERT INTO meetings (classroom_id, number, title, content, youtube_id, status, publish_at, created_by)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING *;

-- name: UpdateMeeting :one
UPDATE meetings SET number = $2, title = $3, content = $4, youtube_id = $5, status = $6, publish_at = $7, updated_at = $8
WHERE id = $1
RETURNING *;

-- name: DeleteMeeting :execrows
DELETE FROM meetings WHERE id = $1;

-- name: ClearMeetingAttachments :exec
DELETE FROM meeting_attachments WHERE meeting_id = $1;

-- name: AddMeetingAttachment :exec
INSERT INTO meeting_attachments (meeting_id, file_id, position) VALUES ($1, $2, $3);

-- name: ListMeetingAttachments :many
SELECT f.* FROM meeting_attachments a JOIN files f ON f.id = a.file_id
WHERE a.meeting_id = $1 ORDER BY a.position;

-- name: RecordMaterialView :exec
INSERT INTO material_views (meeting_id, student_id, first_viewed_at, last_viewed_at)
VALUES ($1, $2, $3, $3)
ON CONFLICT (meeting_id, student_id)
DO UPDATE SET last_viewed_at = EXCLUDED.last_viewed_at, view_count = material_views.view_count + 1;

-- name: ListMaterialViews :many
SELECT * FROM material_views WHERE meeting_id = $1;

-- name: MeetingsForFile :many
SELECT m.* FROM meeting_attachments a JOIN meetings m ON m.id = a.meeting_id WHERE a.file_id = $1;
