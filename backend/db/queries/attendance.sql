-- name: CreateAttendanceSession :one
INSERT INTO attendance_sessions (meeting_id, classroom_id, opens_at, closes_at, created_by)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: GetAttendanceSession :one
SELECT * FROM attendance_sessions WHERE id = $1;

-- name: GetAttendanceSessionByMeeting :one
SELECT * FROM attendance_sessions WHERE meeting_id = $1;

-- name: CloseAttendanceSession :execrows
UPDATE attendance_sessions SET closes_at = $2 WHERE id = $1 AND closes_at > $2;

-- name: ListDueAttendanceSessions :many
SELECT * FROM attendance_sessions WHERE finalized_at IS NULL AND closes_at <= $1 ORDER BY closes_at LIMIT $2;

-- name: MarkAttendanceFinalized :exec
UPDATE attendance_sessions SET finalized_at = $2 WHERE id = $1;

-- name: InsertAttendanceRecord :one
INSERT INTO attendance_records (session_id, student_id, status, source, note, recorded_at, updated_by, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $6)
ON CONFLICT (session_id, student_id) DO NOTHING
RETURNING *;

-- name: UpsertAttendanceRecord :one
INSERT INTO attendance_records (session_id, student_id, status, source, note, recorded_at, updated_by, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $6)
ON CONFLICT (session_id, student_id)
DO UPDATE SET status = EXCLUDED.status, source = EXCLUDED.source, note = EXCLUDED.note,
    updated_by = EXCLUDED.updated_by, updated_at = EXCLUDED.updated_at
RETURNING *;

-- name: GetAttendanceRecord :one
SELECT * FROM attendance_records WHERE id = $1;

-- name: GetStudentAttendanceRecord :one
SELECT * FROM attendance_records WHERE session_id = $1 AND student_id = $2;

-- name: ListAttendanceRecords :many
SELECT * FROM attendance_records WHERE session_id = $1;
