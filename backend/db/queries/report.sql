-- name: ClassRoster :many
SELECT u.id, u.full_name, u.nisn, u.gender, u.last_login_at
FROM class_enrollments e
JOIN users u ON u.id = e.student_id
WHERE e.class_id = $1 AND u.is_active AND u.deleted_at IS NULL
ORDER BY u.full_name, u.id;

-- name: StudentsByID :many
SELECT id, full_name, nisn, gender, last_login_at FROM users
WHERE id = ANY (sqlc.arg(ids)::uuid[])
ORDER BY full_name, id;

-- name: DashboardAttendance :many
SELECT c.id AS class_id, c.name AS class_name,
    count(DISTINCT s.id) AS sessions,
    count(r.id) FILTER (WHERE r.status = 'present') AS present,
    (SELECT count(*) FROM class_enrollments e JOIN users u ON u.id = e.student_id
     WHERE e.class_id = c.id AND u.is_active AND u.deleted_at IS NULL) AS students
FROM classes c
JOIN semesters sm ON sm.academic_year_id = c.academic_year_id AND sm.id = sqlc.arg(semester_id)
LEFT JOIN classrooms cr ON cr.class_id = c.id AND cr.semester_id = sm.id
LEFT JOIN attendance_sessions s ON s.classroom_id = cr.id AND s.opens_at >= sqlc.arg(day_start) AND s.opens_at < sqlc.arg(day_end)
LEFT JOIN attendance_records r ON r.session_id = s.id
WHERE c.deleted_at IS NULL
GROUP BY c.id
ORDER BY c.grade_level, c.name;

-- name: ClassroomsWithoutMaterial :many
SELECT cr.id, c.name AS class_name, sb.name AS subject_name, u.full_name AS teacher_name
FROM classrooms cr
JOIN classes c ON c.id = cr.class_id
JOIN subjects sb ON sb.id = cr.subject_id
JOIN users u ON u.id = cr.teacher_id
WHERE cr.semester_id = sqlc.arg(semester_id)
  AND NOT EXISTS (
    SELECT 1 FROM meetings m
    WHERE m.classroom_id = cr.id AND m.status = 'published'
      AND m.publish_at >= sqlc.arg(since) AND m.publish_at <= sqlc.arg(now))
ORDER BY c.grade_level, c.name, sb.name;

-- name: ActiveQuizStats :one
SELECT count(DISTINCT q.id) AS quizzes,
    count(a.id) FILTER (WHERE a.status IN ('in_progress', 'locked')) AS attempts_running
FROM quizzes q
JOIN classrooms cr ON cr.id = q.classroom_id AND cr.semester_id = sqlc.arg(semester_id)
LEFT JOIN quiz_attempts a ON a.quiz_id = q.id
WHERE q.status = 'published' AND q.opens_at <= sqlc.arg(now) AND q.closes_at > sqlc.arg(now);

-- name: AttendanceCounts :many
SELECT r.student_id,
    count(*) FILTER (WHERE r.status = 'present') AS present,
    count(*) FILTER (WHERE r.status = 'excused') AS excused,
    count(*) FILTER (WHERE r.status = 'sick') AS sick,
    count(*) FILTER (WHERE r.status = 'absent') AS absent
FROM attendance_records r
JOIN attendance_sessions s ON s.id = r.session_id
WHERE s.classroom_id = ANY (sqlc.arg(classroom_ids)::uuid[])
  AND s.opens_at >= sqlc.arg(range_start) AND s.opens_at < sqlc.arg(range_end)
GROUP BY r.student_id;

-- name: CountSessions :one
SELECT count(*) FROM attendance_sessions
WHERE classroom_id = ANY (sqlc.arg(classroom_ids)::uuid[])
  AND opens_at >= sqlc.arg(range_start) AND opens_at < sqlc.arg(range_end);

-- name: ActivityTotals :one
SELECT
    (SELECT count(*) FROM meetings m
     WHERE m.classroom_id = ANY (sqlc.arg(classroom_ids)::uuid[]) AND m.status = 'published' AND m.publish_at <= sqlc.arg(now)) AS materials,
    (SELECT count(*) FROM assignments a
     WHERE a.classroom_id = ANY (sqlc.arg(classroom_ids)::uuid[]) AND a.status = 'published' AND a.publish_at <= sqlc.arg(now)) AS assignments,
    (SELECT count(*) FROM quizzes q
     WHERE q.classroom_id = ANY (sqlc.arg(classroom_ids)::uuid[]) AND q.status = 'published' AND q.opens_at <= sqlc.arg(now)) AS quizzes;

-- name: StudentActivity :many
SELECT st.student_id::uuid AS student_id,
    (SELECT count(*) FROM material_views v JOIN meetings m ON m.id = v.meeting_id
     WHERE v.student_id = st.student_id AND m.classroom_id = ANY (sqlc.arg(classroom_ids)::uuid[])) AS materials_opened,
    (SELECT count(DISTINCT sb.assignment_id) FROM submissions sb JOIN assignments a ON a.id = sb.assignment_id
     WHERE sb.student_id = st.student_id AND a.classroom_id = ANY (sqlc.arg(classroom_ids)::uuid[])) AS assignments_submitted,
    (SELECT count(DISTINCT qa.quiz_id) FROM quiz_attempts qa JOIN quizzes q ON q.id = qa.quiz_id
     WHERE qa.student_id = st.student_id AND qa.status = 'submitted' AND q.classroom_id = ANY (sqlc.arg(classroom_ids)::uuid[])) AS quizzes_taken
FROM unnest(sqlc.arg(student_ids)::uuid[]) AS st(student_id);

-- name: ClassRosters :many
SELECT e.class_id, u.id, u.full_name, u.nisn, u.gender, u.last_login_at
FROM class_enrollments e
JOIN users u ON u.id = e.student_id
WHERE e.class_id = ANY (sqlc.arg(class_ids)::uuid[]) AND u.is_active AND u.deleted_at IS NULL
ORDER BY e.class_id, u.full_name, u.id;

-- name: SemesterFinalizedAttendance :many
SELECT ar.student_id, ar.status
FROM attendance_records ar
JOIN attendance_sessions s ON s.id = ar.session_id
JOIN classrooms r ON r.id = s.classroom_id
JOIN class_enrollments e ON e.class_id = r.class_id AND e.student_id = ar.student_id
WHERE r.semester_id = sqlc.arg(semester_id) AND r.class_id = ANY (sqlc.arg(class_ids)::uuid[]) AND s.finalized_at IS NOT NULL
ORDER BY ar.student_id, s.opens_at DESC, s.id DESC;

-- name: SemesterOverdueAssignments :many
SELECT e.student_id, count(a.id) AS overdue
FROM classrooms r
JOIN class_enrollments e ON e.class_id = r.class_id
JOIN assignments a ON a.classroom_id = r.id
    AND a.status = 'published' AND a.publish_at <= sqlc.arg(now) AND a.due_at < sqlc.arg(now)
WHERE r.semester_id = sqlc.arg(semester_id) AND r.class_id = ANY (sqlc.arg(class_ids)::uuid[])
  AND NOT EXISTS (SELECT 1 FROM submissions sb WHERE sb.assignment_id = a.id AND sb.student_id = e.student_id)
GROUP BY e.student_id;
