-- name: ListAssignments :many
SELECT a.*,
    (SELECT count(*) FROM submissions s WHERE s.assignment_id = a.id AND s.is_current)::int AS submission_count,
    mine.id AS my_submission_id, mine.is_late AS my_submission_late, mine.score AS my_score
FROM assignments a
LEFT JOIN submissions mine ON mine.assignment_id = a.id AND mine.is_current AND mine.student_id = sqlc.narg(viewer_id)
WHERE a.classroom_id = sqlc.arg(classroom_id)
  AND (NOT sqlc.arg(published_only)::boolean OR (a.status = 'published' AND a.publish_at <= sqlc.arg(now)::timestamptz))
ORDER BY a.due_at DESC;

-- name: GetAssignment :one
SELECT * FROM assignments WHERE id = $1;

-- name: CreateAssignment :one
INSERT INTO assignments (classroom_id, title, instructions, due_at, max_score, submission_type, allowed_types,
    max_file_mb, max_files, allow_late, status, publish_at, created_by)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
RETURNING *;

-- name: UpdateAssignment :one
UPDATE assignments SET title = $2, instructions = $3, due_at = $4, max_score = $5, submission_type = $6,
    allowed_types = $7, max_file_mb = $8, max_files = $9, allow_late = $10, status = $11, publish_at = $12, updated_at = $13
WHERE id = $1
RETURNING *;

-- name: DeleteAssignment :execrows
DELETE FROM assignments WHERE assignments.id = $1
  AND NOT EXISTS (SELECT 1 FROM submissions s WHERE s.assignment_id = assignments.id);

-- name: ClearAssignmentAttachments :exec
DELETE FROM assignment_attachments WHERE assignment_id = $1;

-- name: AddAssignmentAttachment :exec
INSERT INTO assignment_attachments (assignment_id, file_id, position) VALUES ($1, $2, $3);

-- name: ListAssignmentAttachments :many
SELECT f.* FROM assignment_attachments a JOIN files f ON f.id = a.file_id
WHERE a.assignment_id = $1 ORDER BY a.position;

-- name: AssignmentsForFile :many
SELECT a.* FROM assignment_attachments x JOIN assignments a ON a.id = x.assignment_id WHERE x.file_id = $1;

-- name: GetSubmissionByIdempotencyKey :one
SELECT * FROM submissions WHERE student_id = $1 AND idempotency_key = $2;

-- name: GetCurrentSubmission :one
SELECT * FROM submissions WHERE assignment_id = $1 AND student_id = $2 AND is_current;

-- name: LockSubmissionSlot :exec
SELECT pg_advisory_xact_lock(hashtextextended(sqlc.arg(assignment_id)::uuid::text || ':' || sqlc.arg(student_id)::uuid::text, 0));

-- name: RetireCurrentSubmission :execrows
UPDATE submissions SET is_current = false WHERE assignment_id = $1 AND student_id = $2 AND is_current AND graded_at IS NULL;

-- name: CreateSubmission :one
INSERT INTO submissions (assignment_id, student_id, version, text_body, is_late, submitted_at, idempotency_key)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING *;

-- name: AddSubmissionFile :exec
INSERT INTO submission_files (submission_id, file_id, sha256, position) VALUES ($1, $2, $3, $4);

-- name: ListSubmissionFiles :many
SELECT f.* FROM submission_files x JOIN files f ON f.id = x.file_id
WHERE x.submission_id = $1 ORDER BY x.position;

-- name: GetSubmission :one
SELECT * FROM submissions WHERE id = $1;

-- name: ListStudentSubmissions :many
SELECT * FROM submissions WHERE assignment_id = $1 AND student_id = $2 ORDER BY version DESC;

-- name: ListCurrentSubmissions :many
SELECT * FROM submissions WHERE assignment_id = $1 AND is_current;

-- name: GradeSubmission :one
UPDATE submissions SET score = $2, feedback = $3, graded_at = $4, graded_by = $5
WHERE id = $1 AND is_current
RETURNING *;

-- name: ListDuplicateFiles :many
SELECT x.sha256, s.id AS submission_id, s.student_id, f.id AS file_id, f.original_name
FROM submission_files x
JOIN submissions s ON s.id = x.submission_id AND s.is_current
JOIN files f ON f.id = x.file_id
WHERE s.assignment_id = $1
  AND x.sha256 IN (
    SELECT x2.sha256 FROM submission_files x2
    JOIN submissions s2 ON s2.id = x2.submission_id AND s2.is_current
    WHERE s2.assignment_id = $1
    GROUP BY x2.sha256
    HAVING count(DISTINCT s2.student_id) > 1
  )
ORDER BY x.sha256, s.student_id;

-- name: SubmissionsForFile :many
SELECT s.* FROM submission_files x JOIN submissions s ON s.id = x.submission_id WHERE x.file_id = $1;

-- name: DeleteExpiredSubmissionFiles :execrows
DELETE FROM submission_files
WHERE (submission_id, file_id) IN (
    SELECT x.submission_id, x.file_id
    FROM submission_files x
    JOIN submissions s ON s.id = x.submission_id
    JOIN assignments a ON a.id = s.assignment_id
    JOIN classrooms c ON c.id = a.classroom_id
    JOIN semesters m ON m.id = c.semester_id
    JOIN academic_years y ON y.id = m.academic_year_id
    WHERE m.grades_locked_at IS NOT NULL AND y.ends_on < sqlc.arg(ended_before)::date
    LIMIT sqlc.arg(batch)
);
