-- name: CreateUser :one
INSERT INTO users (role, username, nisn, nip, full_name, email, password_hash, must_change_password)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING *;

-- name: CountAdmins :one
SELECT count(*) FROM users WHERE role = 'admin' AND deleted_at IS NULL;
