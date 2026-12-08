-- name: ListTeachingAssignments :many
SELECT r.*, c.name AS class_name, c.grade_level, s.code AS subject_code, s.name AS subject_name,
    u.full_name AS teacher_name
FROM classrooms r
JOIN classes c ON c.id = r.class_id
JOIN subjects s ON s.id = r.subject_id
JOIN users u ON u.id = r.teacher_id
WHERE r.semester_id = sqlc.arg(semester_id)
  AND (sqlc.narg(class_id)::uuid IS NULL OR r.class_id = sqlc.narg(class_id))
  AND (sqlc.narg(teacher_id)::uuid IS NULL OR r.teacher_id = sqlc.narg(teacher_id))
ORDER BY c.grade_level, lower(c.name), s.name;

-- name: GetTeachingAssignment :one
SELECT r.*, c.name AS class_name, c.grade_level, s.code AS subject_code, s.name AS subject_name,
    u.full_name AS teacher_name
FROM classrooms r
JOIN classes c ON c.id = r.class_id
JOIN subjects s ON s.id = r.subject_id
JOIN users u ON u.id = r.teacher_id
WHERE r.id = $1;

-- name: CreateTeachingAssignment :one
INSERT INTO classrooms (semester_id, class_id, subject_id, teacher_id, grade_weights)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: InsertTeachingAssignmentIfAbsent :execrows
INSERT INTO classrooms (semester_id, class_id, subject_id, teacher_id, grade_weights)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (semester_id, class_id, subject_id) DO NOTHING;

-- name: UpdateTeachingAssignmentTeacher :one
UPDATE classrooms SET teacher_id = $2, updated_at = $3 WHERE id = $1 RETURNING *;

-- name: DeleteTeachingAssignment :execrows
DELETE FROM classrooms WHERE id = $1;

-- name: ListSemesterAssignmentsRaw :many
SELECT * FROM classrooms WHERE semester_id = $1 ORDER BY id;

-- name: GetClassroomDetail :one
SELECT r.*, c.name AS class_name, c.grade_level, c.academic_year_id, s.code AS subject_code, s.name AS subject_name,
    u.full_name AS teacher_name, sem.is_active AS semester_active
FROM classrooms r
JOIN classes c ON c.id = r.class_id
JOIN subjects s ON s.id = r.subject_id
JOIN users u ON u.id = r.teacher_id
JOIN semesters sem ON sem.id = r.semester_id
WHERE r.id = $1;

-- name: ListClassroomsForTeacher :many
SELECT r.*, c.name AS class_name, c.grade_level, s.code AS subject_code, s.name AS subject_name, u.full_name AS teacher_name
FROM classrooms r
JOIN classes c ON c.id = r.class_id
JOIN subjects s ON s.id = r.subject_id
JOIN users u ON u.id = r.teacher_id
WHERE r.semester_id = $1 AND r.teacher_id = $2
ORDER BY c.grade_level, lower(c.name), s.name;

-- name: ListClassroomsForStudent :many
SELECT r.*, c.name AS class_name, c.grade_level, s.code AS subject_code, s.name AS subject_name, u.full_name AS teacher_name
FROM classrooms r
JOIN classes c ON c.id = r.class_id
JOIN subjects s ON s.id = r.subject_id
JOIN users u ON u.id = r.teacher_id
JOIN semesters sem ON sem.id = r.semester_id
JOIN class_enrollments e ON e.class_id = r.class_id AND e.academic_year_id = sem.academic_year_id
WHERE r.semester_id = $1 AND e.student_id = $2
ORDER BY s.name;

-- name: IsClassroomStudent :one
SELECT EXISTS (
    SELECT 1 FROM classrooms r
    JOIN semesters sem ON sem.id = r.semester_id
    JOIN class_enrollments e ON e.class_id = r.class_id AND e.academic_year_id = sem.academic_year_id
    JOIN users u ON u.id = e.student_id
    WHERE r.id = $1 AND e.student_id = $2 AND u.is_active AND u.deleted_at IS NULL
);

-- name: ListClassroomStudents :many
SELECT u.id, u.full_name, u.nisn, u.gender FROM classrooms r
JOIN semesters sem ON sem.id = r.semester_id
JOIN class_enrollments e ON e.class_id = r.class_id AND e.academic_year_id = sem.academic_year_id
JOIN users u ON u.id = e.student_id
WHERE r.id = $1 AND u.is_active AND u.deleted_at IS NULL
ORDER BY u.full_name;

-- name: TeacherTeachesSubject :one
SELECT EXISTS (SELECT 1 FROM classrooms WHERE teacher_id = $1 AND subject_id = $2);

-- name: UpdateClassroomWeights :execrows
UPDATE classrooms SET grade_weights = $2, updated_at = $3 WHERE id = $1;
