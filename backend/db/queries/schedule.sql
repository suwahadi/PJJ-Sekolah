-- name: ListClassroomSchedules :many
SELECT * FROM schedules WHERE classroom_id = $1 ORDER BY weekday, start_time;

-- name: GetSchedule :one
SELECT * FROM schedules WHERE id = $1;

-- name: CreateSchedule :one
INSERT INTO schedules (classroom_id, weekday, start_time, end_time, meeting_url)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: UpdateSchedule :one
UPDATE schedules SET weekday = $2, start_time = $3, end_time = $4, meeting_url = $5, updated_at = $6
WHERE id = $1
RETURNING *;

-- name: DeleteSchedule :execrows
DELETE FROM schedules WHERE id = $1;

-- name: FindScheduleConflict :one
SELECT s.id, (r.teacher_id = target.teacher_id)::boolean AS same_teacher
FROM schedules s
JOIN classrooms r ON r.id = s.classroom_id
JOIN classrooms target ON target.id = sqlc.arg(classroom_id)
WHERE r.semester_id = target.semester_id
  AND s.weekday = sqlc.arg(weekday)
  AND s.start_time < sqlc.arg(end_time)::time
  AND s.end_time > sqlc.arg(start_time)::time
  AND (r.teacher_id = target.teacher_id OR r.class_id = target.class_id)
  AND (sqlc.narg(exclude_id)::uuid IS NULL OR s.id <> sqlc.narg(exclude_id))
LIMIT 1;

-- name: LockSemesterSchedules :exec
SELECT pg_advisory_xact_lock(hashtextextended(sqlc.arg(semester_id)::uuid::text, 0));

-- name: ListTeacherSchedulesForDay :many
SELECT s.*, c.name AS class_name, sub.name AS subject_name, u.full_name AS teacher_name
FROM schedules s
JOIN classrooms r ON r.id = s.classroom_id
JOIN classes c ON c.id = r.class_id
JOIN subjects sub ON sub.id = r.subject_id
JOIN users u ON u.id = r.teacher_id
WHERE r.semester_id = $1 AND r.teacher_id = $2 AND s.weekday = $3
ORDER BY s.start_time;

-- name: ListStudentSchedulesForDay :many
SELECT s.*, c.name AS class_name, sub.name AS subject_name, u.full_name AS teacher_name
FROM schedules s
JOIN classrooms r ON r.id = s.classroom_id
JOIN classes c ON c.id = r.class_id
JOIN subjects sub ON sub.id = r.subject_id
JOIN users u ON u.id = r.teacher_id
JOIN semesters sem ON sem.id = r.semester_id
JOIN class_enrollments e ON e.class_id = r.class_id AND e.academic_year_id = sem.academic_year_id
WHERE r.semester_id = $1 AND e.student_id = $2 AND s.weekday = $3
ORDER BY s.start_time;
