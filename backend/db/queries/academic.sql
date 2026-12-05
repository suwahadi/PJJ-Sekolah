-- name: ListAcademicYears :many
SELECT * FROM academic_years WHERE deleted_at IS NULL ORDER BY starts_on DESC;

-- name: GetAcademicYear :one
SELECT * FROM academic_years WHERE id = $1 AND deleted_at IS NULL;

-- name: CreateAcademicYear :one
INSERT INTO academic_years (name, starts_on, ends_on) VALUES ($1, $2, $3) RETURNING *;

-- name: UpdateAcademicYear :one
UPDATE academic_years SET name = $2, starts_on = $3, ends_on = $4, updated_at = $5
WHERE id = $1 AND deleted_at IS NULL
RETURNING *;

-- name: SoftDeleteAcademicYear :execrows
UPDATE academic_years SET deleted_at = $2
WHERE academic_years.id = $1 AND academic_years.deleted_at IS NULL
  AND NOT EXISTS (SELECT 1 FROM semesters s WHERE s.academic_year_id = academic_years.id)
  AND NOT EXISTS (SELECT 1 FROM classes c WHERE c.academic_year_id = academic_years.id AND c.deleted_at IS NULL);

-- name: ListSemesters :many
SELECT s.*, y.name AS academic_year_name,
    (SELECT count(*) FROM classrooms r
     WHERE r.semester_id = s.id AND s.grades_locked_at IS NOT NULL
       AND r.grades_snapshot_at IS DISTINCT FROM s.grades_locked_at)::int AS snapshot_pending
FROM semesters s
JOIN academic_years y ON y.id = s.academic_year_id
WHERE (sqlc.narg(academic_year_id)::uuid IS NULL OR s.academic_year_id = sqlc.narg(academic_year_id))
ORDER BY s.starts_on DESC;

-- name: GetSemester :one
SELECT s.*, y.name AS academic_year_name,
    (SELECT count(*) FROM classrooms r
     WHERE r.semester_id = s.id AND s.grades_locked_at IS NOT NULL
       AND r.grades_snapshot_at IS DISTINCT FROM s.grades_locked_at)::int AS snapshot_pending
FROM semesters s
JOIN academic_years y ON y.id = s.academic_year_id
WHERE s.id = $1;

-- name: GetActiveSemester :one
SELECT s.*, y.name AS academic_year_name,
    (SELECT count(*) FROM classrooms r
     WHERE r.semester_id = s.id AND s.grades_locked_at IS NOT NULL
       AND r.grades_snapshot_at IS DISTINCT FROM s.grades_locked_at)::int AS snapshot_pending
FROM semesters s
JOIN academic_years y ON y.id = s.academic_year_id
WHERE s.is_active;

-- name: CreateSemester :one
INSERT INTO semesters (academic_year_id, term, starts_on, ends_on) VALUES ($1, $2, $3, $4) RETURNING *;

-- name: UpdateSemester :one
UPDATE semesters SET starts_on = $2, ends_on = $3, updated_at = $4 WHERE id = $1 RETURNING *;

-- name: DeactivateSemesters :exec
UPDATE semesters SET is_active = false, updated_at = $1 WHERE is_active;

-- name: ActivateSemester :execrows
UPDATE semesters SET is_active = true, updated_at = $2 WHERE id = $1;

-- name: LockSemesterGrades :execrows
UPDATE semesters SET grades_locked_at = $2, updated_at = $2 WHERE id = $1 AND grades_locked_at IS NULL;

-- name: UnlockSemesterGrades :execrows
UPDATE semesters SET grades_locked_at = NULL, updated_at = $2 WHERE id = $1;

-- name: ListMajors :many
SELECT * FROM majors WHERE deleted_at IS NULL ORDER BY code;

-- name: GetMajor :one
SELECT * FROM majors WHERE id = $1 AND deleted_at IS NULL;

-- name: CreateMajor :one
INSERT INTO majors (code, name) VALUES ($1, $2) RETURNING *;

-- name: UpdateMajor :one
UPDATE majors SET code = $2, name = $3, updated_at = $4 WHERE id = $1 AND deleted_at IS NULL RETURNING *;

-- name: SoftDeleteMajor :execrows
UPDATE majors SET deleted_at = $2
WHERE majors.id = $1 AND majors.deleted_at IS NULL
  AND NOT EXISTS (SELECT 1 FROM classes c WHERE c.major_id = majors.id AND c.deleted_at IS NULL);

-- name: ListSubjects :many
SELECT * FROM subjects WHERE deleted_at IS NULL ORDER BY name;

-- name: GetSubject :one
SELECT * FROM subjects WHERE id = $1 AND deleted_at IS NULL;

-- name: CreateSubject :one
INSERT INTO subjects (code, name) VALUES ($1, $2) RETURNING *;

-- name: UpdateSubject :one
UPDATE subjects SET code = $2, name = $3, updated_at = $4 WHERE id = $1 AND deleted_at IS NULL RETURNING *;

-- name: SoftDeleteSubject :execrows
UPDATE subjects SET deleted_at = $2
WHERE subjects.id = $1 AND subjects.deleted_at IS NULL
  AND NOT EXISTS (SELECT 1 FROM classrooms r WHERE r.subject_id = subjects.id);

-- name: ListClasses :many
SELECT c.*, m.code AS major_code, u.full_name AS homeroom_teacher_name,
    (SELECT count(*) FROM class_enrollments e JOIN users s ON s.id = e.student_id
     WHERE e.class_id = c.id AND s.deleted_at IS NULL AND s.is_active)::int AS student_count
FROM classes c
LEFT JOIN majors m ON m.id = c.major_id
LEFT JOIN users u ON u.id = c.homeroom_teacher_id
WHERE c.deleted_at IS NULL AND c.academic_year_id = $1
ORDER BY c.grade_level, lower(c.name);

-- name: GetClass :one
SELECT c.*, m.code AS major_code, u.full_name AS homeroom_teacher_name,
    (SELECT count(*) FROM class_enrollments e JOIN users s ON s.id = e.student_id
     WHERE e.class_id = c.id AND s.deleted_at IS NULL AND s.is_active)::int AS student_count
FROM classes c
LEFT JOIN majors m ON m.id = c.major_id
LEFT JOIN users u ON u.id = c.homeroom_teacher_id
WHERE c.id = $1 AND c.deleted_at IS NULL;

-- name: FindClassByName :one
SELECT * FROM classes WHERE academic_year_id = $1 AND lower(name) = lower(sqlc.arg(name)::text) AND deleted_at IS NULL;

-- name: CreateClass :one
INSERT INTO classes (academic_year_id, grade_level, major_id, name) VALUES ($1, $2, $3, $4) RETURNING *;

-- name: UpdateClass :one
UPDATE classes SET grade_level = $2, major_id = $3, name = $4, updated_at = $5
WHERE id = $1 AND deleted_at IS NULL
RETURNING *;

-- name: SetHomeroomTeacher :one
UPDATE classes SET homeroom_teacher_id = $2, updated_at = $3 WHERE id = $1 AND deleted_at IS NULL RETURNING *;

-- name: SoftDeleteClass :execrows
UPDATE classes SET deleted_at = $2
WHERE classes.id = $1 AND classes.deleted_at IS NULL
  AND NOT EXISTS (SELECT 1 FROM class_enrollments e WHERE e.class_id = classes.id)
  AND NOT EXISTS (SELECT 1 FROM classrooms r WHERE r.class_id = classes.id);

-- name: HomeroomClassForTeacher :one
SELECT c.id FROM classes c
JOIN semesters s ON s.academic_year_id = c.academic_year_id AND s.is_active
WHERE c.homeroom_teacher_id = $1 AND c.deleted_at IS NULL;

-- name: UpsertEnrollment :one
INSERT INTO class_enrollments (class_id, student_id, academic_year_id)
VALUES ($1, $2, $3)
ON CONFLICT (student_id, academic_year_id) DO UPDATE SET class_id = EXCLUDED.class_id, updated_at = now()
RETURNING *;

-- name: InsertEnrollmentIfAbsent :execrows
INSERT INTO class_enrollments (class_id, student_id, academic_year_id)
VALUES ($1, $2, $3)
ON CONFLICT (student_id, academic_year_id) DO NOTHING;

-- name: GetEnrollment :one
SELECT * FROM class_enrollments WHERE student_id = $1 AND academic_year_id = $2;

-- name: ListClassStudentIDs :many
SELECT e.student_id FROM class_enrollments e
JOIN users u ON u.id = e.student_id
WHERE e.class_id = $1 AND u.deleted_at IS NULL AND u.is_active
ORDER BY u.full_name;

-- name: ActiveClassForStudent :one
SELECT c.* FROM class_enrollments e
JOIN classes c ON c.id = e.class_id
JOIN semesters s ON s.academic_year_id = e.academic_year_id AND s.is_active
WHERE e.student_id = $1;

-- name: DeleteSemester :execrows
DELETE FROM semesters
WHERE semesters.id = $1 AND NOT semesters.is_active
  AND NOT EXISTS (SELECT 1 FROM classrooms r WHERE r.semester_id = semesters.id);

-- name: ListYearSemesters :many
SELECT * FROM semesters WHERE academic_year_id = $1 ORDER BY term;
