-- +goose Up
CREATE TABLE final_grades (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    semester_id uuid NOT NULL REFERENCES semesters (id) ON DELETE RESTRICT,
    classroom_id uuid NOT NULL REFERENCES classrooms (id) ON DELETE RESTRICT,
    student_id uuid NOT NULL REFERENCES users (id) ON DELETE RESTRICT,
    assignment_avg numeric(5, 2),
    quiz_avg numeric(5, 2),
    attendance_pct numeric(5, 2),
    assignment_count integer NOT NULL,
    quiz_count integer NOT NULL,
    attendance_count integer NOT NULL,
    final_score numeric(5, 2) NOT NULL,
    passed boolean NOT NULL,
    weights jsonb NOT NULL,
    threshold integer NOT NULL,
    computed_at timestamptz NOT NULL,
    CONSTRAINT final_grades_classroom_student_key UNIQUE (classroom_id, student_id)
);

CREATE INDEX final_grades_semester_idx ON final_grades (semester_id);
CREATE INDEX final_grades_student_idx ON final_grades (student_id);

-- +goose Down
DROP TABLE final_grades;
