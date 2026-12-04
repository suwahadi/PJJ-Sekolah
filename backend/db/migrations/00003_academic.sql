-- +goose Up
ALTER TABLE users ADD COLUMN initial_password text;

CREATE TABLE academic_years (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    name text NOT NULL,
    starts_on date NOT NULL,
    ends_on date NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    deleted_at timestamptz,
    CONSTRAINT academic_years_range CHECK (ends_on > starts_on)
);

CREATE UNIQUE INDEX academic_years_name_key ON academic_years (name) WHERE deleted_at IS NULL;

CREATE TABLE semesters (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    academic_year_id uuid NOT NULL REFERENCES academic_years (id) ON DELETE RESTRICT,
    term smallint NOT NULL CHECK (term IN (1, 2)),
    starts_on date NOT NULL,
    ends_on date NOT NULL,
    is_active boolean NOT NULL DEFAULT false,
    grades_locked_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT semesters_range CHECK (ends_on > starts_on),
    CONSTRAINT semesters_year_term_key UNIQUE (academic_year_id, term)
);

CREATE UNIQUE INDEX semesters_single_active ON semesters (is_active) WHERE is_active;

CREATE TABLE majors (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    code text NOT NULL,
    name text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    deleted_at timestamptz
);

CREATE UNIQUE INDEX majors_code_key ON majors (lower(code)) WHERE deleted_at IS NULL;

CREATE TABLE classes (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    academic_year_id uuid NOT NULL REFERENCES academic_years (id) ON DELETE RESTRICT,
    grade_level smallint NOT NULL CHECK (grade_level BETWEEN 1 AND 12),
    major_id uuid REFERENCES majors (id) ON DELETE RESTRICT,
    name text NOT NULL,
    homeroom_teacher_id uuid REFERENCES users (id) ON DELETE RESTRICT,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    deleted_at timestamptz
);

CREATE UNIQUE INDEX classes_year_name_key ON classes (academic_year_id, lower(name)) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX classes_year_homeroom_key ON classes (academic_year_id, homeroom_teacher_id)
    WHERE homeroom_teacher_id IS NOT NULL AND deleted_at IS NULL;

CREATE TABLE class_enrollments (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    class_id uuid NOT NULL REFERENCES classes (id) ON DELETE RESTRICT,
    student_id uuid NOT NULL REFERENCES users (id) ON DELETE RESTRICT,
    academic_year_id uuid NOT NULL REFERENCES academic_years (id) ON DELETE RESTRICT,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT class_enrollments_student_year_key UNIQUE (student_id, academic_year_id)
);

CREATE INDEX class_enrollments_class_idx ON class_enrollments (class_id);

CREATE TABLE subjects (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    code text NOT NULL,
    name text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    deleted_at timestamptz
);

CREATE UNIQUE INDEX subjects_code_key ON subjects (lower(code)) WHERE deleted_at IS NULL;

CREATE TABLE classrooms (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    semester_id uuid NOT NULL REFERENCES semesters (id) ON DELETE RESTRICT,
    class_id uuid NOT NULL REFERENCES classes (id) ON DELETE RESTRICT,
    subject_id uuid NOT NULL REFERENCES subjects (id) ON DELETE RESTRICT,
    teacher_id uuid NOT NULL REFERENCES users (id) ON DELETE RESTRICT,
    grade_weights jsonb NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT classrooms_semester_class_subject_key UNIQUE (semester_id, class_id, subject_id)
);

CREATE INDEX classrooms_teacher_idx ON classrooms (teacher_id, semester_id);
CREATE INDEX classrooms_class_idx ON classrooms (class_id, semester_id);

CREATE TABLE import_jobs (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    entity text NOT NULL CHECK (entity IN ('teachers', 'students')),
    status text NOT NULL CHECK (status IN ('previewed', 'committing', 'committed', 'failed')),
    file_name text NOT NULL,
    total_rows integer NOT NULL,
    valid_rows jsonb NOT NULL,
    row_errors jsonb NOT NULL,
    failure_code text,
    created_by uuid NOT NULL REFERENCES users (id) ON DELETE RESTRICT,
    created_at timestamptz NOT NULL DEFAULT now(),
    committed_at timestamptz
);

-- +goose Down
DROP TABLE import_jobs;
DROP TABLE classrooms;
DROP TABLE subjects;
DROP TABLE class_enrollments;
DROP TABLE classes;
DROP TABLE majors;
DROP TABLE semesters;
DROP TABLE academic_years;
ALTER TABLE users DROP COLUMN initial_password;
