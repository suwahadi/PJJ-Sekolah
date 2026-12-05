-- name: AssignmentTotals :many
WITH roster AS (
    SELECT e.student_id FROM classrooms r
    JOIN semesters sem ON sem.id = r.semester_id
    JOIN class_enrollments e ON e.class_id = r.class_id AND e.academic_year_id = sem.academic_year_id
    WHERE r.id = sqlc.arg(classroom_id)
)
SELECT ro.student_id,
    count(a.id) FILTER (WHERE s.score IS NOT NULL OR (s.id IS NULL AND a.due_at <= sqlc.arg(now)))::int AS counted,
    coalesce(sum(CASE WHEN s.score IS NOT NULL THEN s.score * 100.0 / a.max_score ELSE 0 END)
        FILTER (WHERE s.score IS NOT NULL OR (s.id IS NULL AND a.due_at <= sqlc.arg(now))), 0)::float8 AS total
FROM roster ro
LEFT JOIN assignments a ON a.classroom_id = sqlc.arg(classroom_id) AND a.status = 'published' AND a.publish_at <= sqlc.arg(now)
LEFT JOIN submissions s ON s.assignment_id = a.id AND s.student_id = ro.student_id AND s.is_current
GROUP BY ro.student_id;

-- name: QuizTotals :many
WITH roster AS (
    SELECT e.student_id FROM classrooms r
    JOIN semesters sem ON sem.id = r.semester_id
    JOIN class_enrollments e ON e.class_id = r.class_id AND e.academic_year_id = sem.academic_year_id
    WHERE r.id = sqlc.arg(classroom_id)
), best AS (
    SELECT a.quiz_id, a.student_id, max(a.score) AS score FROM quiz_attempts a
    JOIN quizzes q ON q.id = a.quiz_id
    WHERE q.classroom_id = sqlc.arg(classroom_id) AND a.status = 'submitted'
      AND (NOT sqlc.arg(hide_unreleased)::boolean OR q.show_score OR q.closes_at <= sqlc.arg(closed_before))
    GROUP BY a.quiz_id, a.student_id
)
SELECT ro.student_id,
    count(q.id) FILTER (WHERE b.score IS NOT NULL OR q.closes_at <= sqlc.arg(now))::int AS counted,
    coalesce(sum(coalesce(b.score, 0)) FILTER (WHERE b.score IS NOT NULL OR q.closes_at <= sqlc.arg(now)), 0)::float8 AS total
FROM roster ro
LEFT JOIN quizzes q ON q.classroom_id = sqlc.arg(classroom_id) AND q.status = 'published'
LEFT JOIN best b ON b.quiz_id = q.id AND b.student_id = ro.student_id
GROUP BY ro.student_id;

-- name: AttendanceTotals :many
SELECT ar.student_id,
    count(*)::int AS counted,
    count(*) FILTER (WHERE ar.status = 'present')::int AS present
FROM attendance_sessions s
JOIN attendance_records ar ON ar.session_id = s.id
WHERE s.classroom_id = $1 AND s.finalized_at IS NOT NULL
GROUP BY ar.student_id;

-- name: ListFinalGrades :many
SELECT * FROM final_grades WHERE classroom_id = $1;

-- name: DeleteFinalGrades :exec
DELETE FROM final_grades WHERE classroom_id = $1;

-- name: InsertFinalGrades :copyfrom
INSERT INTO final_grades (semester_id, classroom_id, student_id, assignment_avg, quiz_avg, attendance_pct, assignment_count, quiz_count, attendance_count, final_score, passed, weights, threshold, computed_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14);

-- name: MarkClassroomSnapshot :exec
UPDATE classrooms SET grades_snapshot_at = $2 WHERE id = $1;

-- name: ClassroomSnapshotAt :one
SELECT grades_snapshot_at FROM classrooms WHERE id = $1;

-- name: ListSemesterClassroomIDs :many
SELECT id FROM classrooms WHERE semester_id = $1 ORDER BY id;

-- name: ListClassClassroomIDs :many
SELECT r.id FROM classrooms r JOIN subjects sub ON sub.id = r.subject_id
WHERE r.class_id = $1 AND r.semester_id = $2 ORDER BY sub.code;

-- name: GradesLockForWrite :one
SELECT grades_locked_at FROM semesters WHERE id = $1 FOR SHARE;

-- name: SemesterClassrooms :many
SELECT r.id, r.class_id, sub.code AS subject_code, r.grade_weights, r.grades_snapshot_at
FROM classrooms r
JOIN subjects sub ON sub.id = r.subject_id
WHERE r.semester_id = sqlc.arg(semester_id) AND r.class_id = ANY (sqlc.arg(class_ids)::uuid[])
ORDER BY r.class_id, sub.code, r.id;

-- name: SemesterRosters :many
SELECT r.id AS classroom_id, e.student_id
FROM classrooms r
JOIN semesters sem ON sem.id = r.semester_id
JOIN class_enrollments e ON e.class_id = r.class_id AND e.academic_year_id = sem.academic_year_id
JOIN users u ON u.id = e.student_id
WHERE r.semester_id = sqlc.arg(semester_id) AND r.class_id = ANY (sqlc.arg(class_ids)::uuid[])
  AND u.is_active AND u.deleted_at IS NULL;

-- name: SemesterAssignmentTotals :many
WITH roster AS (
    SELECT r.id AS classroom_id, e.student_id FROM classrooms r
    JOIN semesters sem ON sem.id = r.semester_id
    JOIN class_enrollments e ON e.class_id = r.class_id AND e.academic_year_id = sem.academic_year_id
    WHERE r.semester_id = sqlc.arg(semester_id) AND r.class_id = ANY (sqlc.arg(class_ids)::uuid[])
)
SELECT ro.classroom_id, ro.student_id,
    count(a.id) FILTER (WHERE s.score IS NOT NULL OR (s.id IS NULL AND a.due_at <= sqlc.arg(now)))::int AS counted,
    coalesce(sum(CASE WHEN s.score IS NOT NULL THEN s.score * 100.0 / a.max_score ELSE 0 END)
        FILTER (WHERE s.score IS NOT NULL OR (s.id IS NULL AND a.due_at <= sqlc.arg(now))), 0)::float8 AS total
FROM roster ro
LEFT JOIN assignments a ON a.classroom_id = ro.classroom_id AND a.status = 'published' AND a.publish_at <= sqlc.arg(now)
LEFT JOIN submissions s ON s.assignment_id = a.id AND s.student_id = ro.student_id AND s.is_current
GROUP BY ro.classroom_id, ro.student_id;

-- name: SemesterQuizTotals :many
WITH rooms AS (
    SELECT r.id, r.class_id, sem.academic_year_id FROM classrooms r
    JOIN semesters sem ON sem.id = r.semester_id
    WHERE r.semester_id = sqlc.arg(semester_id) AND r.class_id = ANY (sqlc.arg(class_ids)::uuid[])
), roster AS (
    SELECT rooms.id AS classroom_id, e.student_id FROM rooms
    JOIN class_enrollments e ON e.class_id = rooms.class_id AND e.academic_year_id = rooms.academic_year_id
), best AS (
    SELECT a.quiz_id, a.student_id, max(a.score) AS score FROM quiz_attempts a
    JOIN quizzes q ON q.id = a.quiz_id
    WHERE q.classroom_id IN (SELECT id FROM rooms) AND a.status = 'submitted'
    GROUP BY a.quiz_id, a.student_id
)
SELECT ro.classroom_id, ro.student_id,
    count(q.id) FILTER (WHERE b.score IS NOT NULL OR q.closes_at <= sqlc.arg(now))::int AS counted,
    coalesce(sum(coalesce(b.score, 0)) FILTER (WHERE b.score IS NOT NULL OR q.closes_at <= sqlc.arg(now)), 0)::float8 AS total
FROM roster ro
LEFT JOIN quizzes q ON q.classroom_id = ro.classroom_id AND q.status = 'published'
LEFT JOIN best b ON b.quiz_id = q.id AND b.student_id = ro.student_id
GROUP BY ro.classroom_id, ro.student_id;

-- name: SemesterAttendanceTotals :many
SELECT s.classroom_id, ar.student_id,
    count(*)::int AS counted,
    count(*) FILTER (WHERE ar.status = 'present')::int AS present
FROM attendance_sessions s
JOIN classrooms r ON r.id = s.classroom_id
JOIN attendance_records ar ON ar.session_id = s.id
WHERE r.semester_id = sqlc.arg(semester_id) AND r.class_id = ANY (sqlc.arg(class_ids)::uuid[]) AND s.finalized_at IS NOT NULL
GROUP BY s.classroom_id, ar.student_id;

-- name: SemesterFinalScores :many
SELECT f.classroom_id, f.student_id, f.final_score
FROM final_grades f
JOIN classrooms r ON r.id = f.classroom_id
WHERE r.semester_id = sqlc.arg(semester_id) AND r.class_id = ANY (sqlc.arg(class_ids)::uuid[]);
