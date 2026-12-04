-- name: ListQuestions :many
SELECT * FROM questions
WHERE subject_id = sqlc.arg(subject_id) AND deleted_at IS NULL
  AND (sqlc.narg(difficulty)::text IS NULL OR difficulty = sqlc.narg(difficulty))
  AND (sqlc.narg(type)::text IS NULL OR type = sqlc.narg(type))
  AND (sqlc.narg(tag)::text IS NULL OR sqlc.narg(tag) = ANY (tags))
  AND (sqlc.narg(search)::text IS NULL OR strpos(lower(body), lower(sqlc.narg(search))) > 0)
  AND (sqlc.narg(after)::uuid IS NULL OR id < sqlc.narg(after))
ORDER BY id DESC
LIMIT sqlc.arg(row_limit);

-- name: GetQuestion :one
SELECT * FROM questions WHERE id = $1 AND deleted_at IS NULL;

-- name: CreateQuestion :one
INSERT INTO questions (subject_id, owner_id, type, difficulty, body, media_file_id, explanation, weight, tags)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
RETURNING *;

-- name: UpdateQuestion :one
UPDATE questions SET type = $2, difficulty = $3, body = $4, media_file_id = $5, explanation = $6, weight = $7,
    tags = $8, updated_at = $9
WHERE id = $1 AND deleted_at IS NULL
RETURNING *;

-- name: SoftDeleteQuestion :execrows
UPDATE questions SET deleted_at = $2 WHERE id = $1 AND deleted_at IS NULL;

-- name: DeleteQuestionOptions :exec
DELETE FROM question_options WHERE question_id = $1;

-- name: CreateQuestionOption :one
INSERT INTO question_options (question_id, position, body, media_file_id, is_correct)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: ListOptionsForQuestions :many
SELECT * FROM question_options WHERE question_id = ANY (sqlc.arg(question_ids)::uuid[]) ORDER BY question_id, position;

-- name: GetQuestionsByIDs :many
SELECT * FROM questions WHERE id = ANY (sqlc.arg(ids)::uuid[]) AND subject_id = sqlc.arg(subject_id) AND deleted_at IS NULL;

-- name: ListPoolQuestionIDs :many
SELECT id FROM questions
WHERE subject_id = sqlc.arg(subject_id) AND deleted_at IS NULL
  AND difficulty = sqlc.arg(difficulty)
  AND (cardinality(sqlc.arg(tags)::text[]) = 0 OR tags && sqlc.arg(tags)::text[])
ORDER BY id;

-- name: ListQuestionTags :many
SELECT DISTINCT tag::text FROM questions, unnest(tags) AS tag
WHERE subject_id = $1 AND deleted_at IS NULL
ORDER BY tag;

-- name: SubjectsForQuestionFile :many
SELECT DISTINCT q.subject_id FROM questions q
LEFT JOIN question_options o ON o.question_id = q.id
WHERE q.media_file_id = sqlc.arg(file_id) OR o.media_file_id = sqlc.arg(file_id);
