-- name: CreateUser :one
INSERT INTO users (role, username, nisn, nip, full_name, gender, email, phone, password_hash, must_change_password, initial_password)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
RETURNING *;

-- name: CountAdmins :one
SELECT count(*) FROM users WHERE role = 'admin' AND deleted_at IS NULL;

-- name: ListUsers :many
SELECT u.id, u.role, u.username, u.nisn, u.nip, u.full_name, u.gender, u.email, u.phone, u.must_change_password, u.is_active,
    u.last_login_at, u.created_at, c.id AS class_id, c.name AS class_name
FROM users u
LEFT JOIN class_enrollments e ON e.student_id = u.id AND e.academic_year_id = sqlc.narg(academic_year_id)
LEFT JOIN classes c ON c.id = e.class_id
WHERE u.role = sqlc.arg(role) AND u.deleted_at IS NULL
  AND (sqlc.narg(search)::text IS NULL
       OR strpos(lower(u.full_name), lower(sqlc.narg(search))) > 0
       OR u.nisn = sqlc.narg(search) OR u.nip = sqlc.narg(search))
  AND (sqlc.narg(is_active)::boolean IS NULL OR u.is_active = sqlc.narg(is_active))
  AND (sqlc.narg(gender)::text IS NULL
       OR (sqlc.narg(gender) = 'unset' AND u.gender IS NULL)
       OR u.gender = sqlc.narg(gender))
  AND (sqlc.narg(class_id)::uuid IS NULL OR e.class_id = sqlc.narg(class_id))
  AND (sqlc.narg(after)::uuid IS NULL OR u.id < sqlc.narg(after))
ORDER BY u.id DESC
LIMIT sqlc.arg(row_limit);

-- name: GetUserWithClass :one
SELECT u.id, u.role, u.username, u.nisn, u.nip, u.full_name, u.gender, u.email, u.phone, u.must_change_password, u.is_active,
    u.last_login_at, u.created_at, c.id AS class_id, c.name AS class_name
FROM users u
LEFT JOIN class_enrollments e ON e.student_id = u.id AND e.academic_year_id = sqlc.narg(academic_year_id)
LEFT JOIN classes c ON c.id = e.class_id
WHERE u.id = sqlc.arg(id) AND u.deleted_at IS NULL;

-- name: UpdateUserProfile :one
UPDATE users SET full_name = $2, nisn = $3, nip = $4, email = $5, gender = $6, phone = $7, updated_at = $8
WHERE id = $1 AND deleted_at IS NULL
RETURNING *;

-- name: SetUserActive :execrows
UPDATE users SET is_active = $2, updated_at = $3 WHERE id = $1 AND deleted_at IS NULL AND role <> 'admin';

-- name: IsActiveUserWithRole :one
SELECT EXISTS (
    SELECT 1 FROM users WHERE id = $1 AND role = $2 AND is_active AND deleted_at IS NULL
);

-- name: TakenIdentifiers :many
SELECT coalesce(nisn, nip)::text AS identifier FROM users
WHERE deleted_at IS NULL AND (nisn = ANY(sqlc.arg(identifiers)::text[]) OR nip = ANY(sqlc.arg(identifiers)::text[]));

-- name: CreateImportJob :one
INSERT INTO import_jobs (entity, status, file_name, total_rows, valid_rows, row_errors, created_by)
VALUES ($1, 'previewed', $2, $3, $4, $5, $6)
RETURNING *;

-- name: GetImportJob :one
SELECT * FROM import_jobs WHERE id = $1;

-- name: MarkImportCommitting :execrows
UPDATE import_jobs SET status = 'committing', committing_at = $2 WHERE id = $1 AND status = 'previewed';

-- name: FailStuckImports :execrows
UPDATE import_jobs SET status = 'failed', failure_code = sqlc.arg(failure_code)
WHERE status = 'committing' AND (committing_at IS NULL OR committing_at < sqlc.arg(before)::timestamptz);

-- name: MarkImportCommitted :exec
UPDATE import_jobs SET status = 'committed', committed_at = $2, failure_code = NULL WHERE id = $1;

-- name: MarkImportFailed :exec
UPDATE import_jobs SET status = 'failed', failure_code = $2 WHERE id = $1;

-- name: DeleteImportJobsBefore :execrows
DELETE FROM import_jobs WHERE created_at < $1;

-- name: ListActiveUserIDs :many
SELECT id FROM users
WHERE is_active AND deleted_at IS NULL AND role::text = ANY (sqlc.arg(roles)::text[])
ORDER BY id;

-- name: ListClassCredentials :many
SELECT u.id, u.full_name, u.nisn, u.initial_password, u.must_change_password
FROM class_enrollments e
JOIN users u ON u.id = e.student_id
WHERE e.class_id = $1 AND u.is_active AND u.deleted_at IS NULL
ORDER BY u.full_name, u.id;
