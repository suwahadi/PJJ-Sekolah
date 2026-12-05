-- name: ListQuizzes :many
SELECT q.*,
    (SELECT count(*) FROM quiz_attempts a WHERE a.quiz_id = q.id AND a.status <> 'void')::int AS attempt_count,
    (SELECT count(*) FROM quiz_attempts a WHERE a.quiz_id = q.id AND a.student_id = sqlc.narg(viewer_id) AND a.status <> 'void')::int AS my_attempt_count,
    (SELECT max(a.score) FROM quiz_attempts a WHERE q.show_score AND a.quiz_id = q.id AND a.student_id = sqlc.narg(viewer_id) AND a.status = 'submitted')::numeric AS my_best_score,
    (SELECT a.id FROM quiz_attempts a WHERE a.quiz_id = q.id AND a.student_id = sqlc.narg(viewer_id) AND a.status IN ('in_progress', 'locked') LIMIT 1)::uuid AS open_attempt_id
FROM quizzes q
WHERE q.classroom_id = sqlc.arg(classroom_id)
  AND (NOT sqlc.arg(published_only)::boolean OR q.status = 'published')
ORDER BY q.opens_at DESC;

-- name: GetQuiz :one
SELECT * FROM quizzes WHERE id = $1;

-- name: CreateQuiz :one
INSERT INTO quizzes (classroom_id, title, instructions, opens_at, closes_at, duration_minutes, max_attempts,
    shuffle_questions, shuffle_options, show_score, show_review, selection_mode, package_rules, anti_cheat, status, created_by)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16)
RETURNING *;

-- name: UpdateQuiz :one
UPDATE quizzes SET title = $2, instructions = $3, opens_at = $4, closes_at = $5, duration_minutes = $6, max_attempts = $7,
    shuffle_questions = $8, shuffle_options = $9, show_score = $10, show_review = $11, selection_mode = $12,
    package_rules = $13, anti_cheat = $14, status = $15, updated_at = $16
WHERE id = $1
RETURNING *;

-- name: DeleteQuiz :execrows
DELETE FROM quizzes WHERE quizzes.id = $1 AND NOT EXISTS (SELECT 1 FROM quiz_attempts a WHERE a.quiz_id = quizzes.id);

-- name: ClearQuizQuestions :exec
DELETE FROM quiz_questions WHERE quiz_id = $1;

-- name: AddQuizQuestion :exec
INSERT INTO quiz_questions (quiz_id, question_id, position) VALUES ($1, $2, $3);

-- name: ListQuizQuestionIDs :many
SELECT question_id FROM quiz_questions WHERE quiz_id = $1 ORDER BY position;

-- name: CountQuizAttempts :one
SELECT count(*)::int FROM quiz_attempts WHERE quiz_id = $1;

-- name: CountStudentAttempts :one
SELECT count(*)::int FROM quiz_attempts WHERE quiz_id = $1 AND student_id = $2 AND status <> 'void';

-- name: NextAttemptNumber :one
SELECT (coalesce(max(attempt_no), 0) + 1)::int FROM quiz_attempts WHERE quiz_id = $1 AND student_id = $2;

-- name: GetOpenAttempt :one
SELECT * FROM quiz_attempts WHERE quiz_id = $1 AND student_id = $2 AND status IN ('in_progress', 'locked');

-- name: CreateAttempt :one
INSERT INTO quiz_attempts (quiz_id, student_id, attempt_no, seed, session_id, status, started_at, deadline_at)
VALUES ($1, $2, $3, $4, $5, 'in_progress', $6, $7)
RETURNING *;

-- name: InsertQuestionSnapshots :exec
INSERT INTO question_snapshots (sha256, snapshot)
SELECT DISTINCT sha256(convert_to(s::text, 'UTF8')), s
FROM unnest(sqlc.arg(snapshots)::jsonb[]) AS s
ON CONFLICT (sha256) DO NOTHING;

-- name: QuestionSnapshotIDs :many
SELECT u.ord::int AS ord, q.id
FROM unnest(sqlc.arg(snapshots)::jsonb[]) WITH ORDINALITY AS u(s, ord)
JOIN question_snapshots q ON q.sha256 = sha256(convert_to(u.s::text, 'UTF8'))
ORDER BY u.ord;

-- name: CreateAttemptItems :copyfrom
INSERT INTO attempt_items (attempt_id, position, question_id, snapshot_id, option_map, max_points, file_ids)
VALUES ($1, $2, $3, $4, $5, $6, $7);

-- name: GetAttempt :one
SELECT * FROM quiz_attempts WHERE id = $1;

-- name: LockAttempt :one
SELECT * FROM quiz_attempts WHERE id = $1 FOR UPDATE;

-- name: ListAttemptItems :many
SELECT i.id, i.attempt_id, i.position, i.question_id, coalesce(qs.snapshot, i.snapshot)::jsonb AS snapshot,
    i.option_map, i.max_points, i.file_ids
FROM attempt_items i
LEFT JOIN question_snapshots qs ON qs.id = i.snapshot_id
WHERE i.attempt_id = $1
ORDER BY i.position;

-- name: GetAttemptItem :one
SELECT i.id, i.attempt_id, i.position, i.question_id, coalesce(qs.snapshot, i.snapshot)::jsonb AS snapshot,
    i.option_map, i.max_points, i.file_ids
FROM attempt_items i
LEFT JOIN question_snapshots qs ON qs.id = i.snapshot_id
WHERE i.id = $1 AND i.attempt_id = $2;

-- name: ListAttemptAnswers :many
SELECT * FROM attempt_answers WHERE attempt_id = $1;

-- name: UpsertAttemptAnswer :one
INSERT INTO attempt_answers (attempt_id, item_id, question_id, option_id, essay_text, revision, idempotency_key, answered_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
ON CONFLICT (item_id) DO UPDATE SET option_id = EXCLUDED.option_id, essay_text = EXCLUDED.essay_text,
    revision = EXCLUDED.revision, idempotency_key = EXCLUDED.idempotency_key, answered_at = EXCLUDED.answered_at
WHERE attempt_answers.revision < EXCLUDED.revision
RETURNING *;

-- name: GetAnswerByItem :one
SELECT * FROM attempt_answers WHERE item_id = $1;

-- name: GetAnswer :one
SELECT * FROM attempt_answers WHERE id = $1;

-- name: SetAnswerScores :exec
UPDATE attempt_answers SET score = v.score
FROM (SELECT unnest(sqlc.arg(ids)::uuid[]) AS id, unnest(sqlc.arg(scores)::numeric[]) AS score) AS v
WHERE attempt_answers.id = v.id;

-- name: GradeAnswer :one
UPDATE attempt_answers SET score = $2, graded_by = $3, graded_at = $4 WHERE id = $1 RETURNING *;

-- name: UpdateAttemptViolations :one
UPDATE quiz_attempts SET violation_count = $2, strikes = $3, last_violation_at = $4, status = $5, locked_at = $6
WHERE id = $1
RETURNING *;

-- name: InsertExamEvent :one
INSERT INTO exam_events (attempt_id, type, counted, server_time, client_meta) VALUES ($1, $2, $3, $4, $5) RETURNING *;

-- name: ListAttemptEvents :many
SELECT * FROM exam_events WHERE attempt_id = $1 ORDER BY server_time, id;

-- name: SubmitAttempt :one
UPDATE quiz_attempts SET status = 'submitted', submitted_at = $2, submit_reason = $3, score = $4, needs_review = $5,
    locked_at = NULL
WHERE id = $1 AND status IN ('in_progress', 'locked')
RETURNING *;

-- name: UpdateAttemptScore :exec
UPDATE quiz_attempts SET score = $2, needs_review = $3 WHERE id = $1;

-- name: UnlockAttempt :one
UPDATE quiz_attempts SET status = 'in_progress', strikes = 0, locked_at = NULL, deadline_at = $2,
    session_id = '00000000-0000-0000-0000-000000000000'
WHERE id = $1 AND status IN ('in_progress', 'locked')
RETURNING *;

-- name: BindAttemptSession :exec
UPDATE quiz_attempts SET session_id = $2 WHERE id = $1;

-- name: ExtendAttempt :one
UPDATE quiz_attempts SET deadline_at = $2 WHERE id = $1 AND status IN ('in_progress', 'locked') RETURNING *;

-- name: VoidAttempt :one
UPDATE quiz_attempts SET status = 'void', locked_at = NULL WHERE id = $1 AND status <> 'void' RETURNING *;

-- name: ListQuizAttempts :many
SELECT a.*, u.full_name AS student_name,
    (SELECT count(*) FROM attempt_items i WHERE i.attempt_id = a.id)::int AS item_count,
    (SELECT count(*) FROM attempt_answers x WHERE x.attempt_id = a.id)::int AS answered_count
FROM quiz_attempts a
JOIN users u ON u.id = a.student_id
WHERE a.quiz_id = $1
ORDER BY u.full_name, a.attempt_no;

-- name: ListOverdueAttempts :many
SELECT a.id FROM quiz_attempts a
JOIN quizzes q ON q.id = a.quiz_id
WHERE a.status IN ('in_progress', 'locked') AND a.deadline_at < sqlc.arg(cutoff)
  AND (a.status = 'in_progress' OR sqlc.arg(timer_runs_when_locked)::boolean OR q.closes_at < sqlc.arg(cutoff))
ORDER BY a.deadline_at
LIMIT sqlc.arg(batch);

-- name: QuizHasLiveAttempt :one
SELECT EXISTS (
    SELECT 1 FROM quiz_attempts
    WHERE quiz_id = sqlc.arg(quiz_id) AND status IN ('in_progress', 'locked')
      AND (deadline_at > sqlc.arg(cutoff) OR (status = 'locked' AND NOT sqlc.arg(timer_runs_when_locked)::boolean))
);

-- name: GetAttemptStudent :one
SELECT full_name, nisn FROM users WHERE id = $1;

-- name: ListUngradedEssays :many
SELECT x.*, coalesce(qs.snapshot, i.snapshot)::jsonb AS snapshot, i.max_points, a.student_id, u.full_name AS student_name
FROM attempt_answers x
JOIN attempt_items i ON i.id = x.item_id
LEFT JOIN question_snapshots qs ON qs.id = i.snapshot_id
JOIN quiz_attempts a ON a.id = x.attempt_id
JOIN users u ON u.id = a.student_id
WHERE a.quiz_id = $1 AND a.status = 'submitted' AND x.essay_text IS NOT NULL AND x.graded_at IS NULL
ORDER BY u.full_name, i.position;

-- name: ListAnalysisRows :many
SELECT a.id AS attempt_id, a.score AS attempt_score, i.question_id, coalesce(qs.snapshot, i.snapshot)::jsonb AS snapshot, i.max_points,
    x.option_id, x.score AS answer_score
FROM quiz_attempts a
JOIN attempt_items i ON i.attempt_id = a.id
LEFT JOIN question_snapshots qs ON qs.id = i.snapshot_id
LEFT JOIN attempt_answers x ON x.item_id = i.id
WHERE a.quiz_id = $1 AND a.status = 'submitted'
ORDER BY a.id, i.position;

-- name: StudentHasAttemptFile :one
SELECT EXISTS (
    SELECT 1 FROM attempt_items i JOIN quiz_attempts a ON a.id = i.attempt_id
    WHERE a.student_id = $1 AND i.file_ids @> ARRAY[sqlc.arg(file_id)::uuid]
);

-- name: DeleteExamEventsBefore :execrows
DELETE FROM exam_events WHERE server_time < $1;
