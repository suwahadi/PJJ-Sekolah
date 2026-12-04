-- +goose Up
CREATE TABLE questions (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    subject_id uuid NOT NULL REFERENCES subjects (id) ON DELETE RESTRICT,
    owner_id uuid NOT NULL REFERENCES users (id) ON DELETE RESTRICT,
    type text NOT NULL CHECK (type IN ('mcq', 'essay')),
    difficulty text NOT NULL CHECK (difficulty IN ('easy', 'medium', 'hard')),
    body text NOT NULL,
    media_file_id uuid REFERENCES files (id) ON DELETE RESTRICT,
    explanation text NOT NULL DEFAULT '',
    weight integer NOT NULL CHECK (weight BETWEEN 1 AND 100),
    tags text[] NOT NULL DEFAULT '{}',
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    deleted_at timestamptz
);

CREATE INDEX questions_subject_idx ON questions (subject_id, difficulty) WHERE deleted_at IS NULL;
CREATE INDEX questions_tags_idx ON questions USING gin (tags);
CREATE INDEX questions_media_idx ON questions (media_file_id) WHERE media_file_id IS NOT NULL;

CREATE TABLE question_options (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    question_id uuid NOT NULL REFERENCES questions (id) ON DELETE CASCADE,
    position integer NOT NULL,
    body text NOT NULL,
    media_file_id uuid REFERENCES files (id) ON DELETE RESTRICT,
    is_correct boolean NOT NULL,
    CONSTRAINT question_options_position_key UNIQUE (question_id, position)
);

CREATE INDEX question_options_media_idx ON question_options (media_file_id) WHERE media_file_id IS NOT NULL;

CREATE TABLE quizzes (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    classroom_id uuid NOT NULL REFERENCES classrooms (id) ON DELETE RESTRICT,
    title text NOT NULL,
    instructions text NOT NULL DEFAULT '',
    opens_at timestamptz NOT NULL,
    closes_at timestamptz NOT NULL,
    duration_minutes integer NOT NULL CHECK (duration_minutes > 0),
    max_attempts integer NOT NULL CHECK (max_attempts > 0),
    shuffle_questions boolean NOT NULL,
    shuffle_options boolean NOT NULL,
    show_score boolean NOT NULL,
    show_review boolean NOT NULL,
    selection_mode text NOT NULL CHECK (selection_mode IN ('manual', 'package')),
    package_rules jsonb NOT NULL DEFAULT '[]',
    anti_cheat jsonb NOT NULL,
    status text NOT NULL CHECK (status IN ('draft', 'published')),
    created_by uuid NOT NULL REFERENCES users (id) ON DELETE RESTRICT,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT quizzes_window CHECK (closes_at > opens_at)
);

CREATE INDEX quizzes_classroom_idx ON quizzes (classroom_id, opens_at);

CREATE TABLE quiz_questions (
    quiz_id uuid NOT NULL REFERENCES quizzes (id) ON DELETE CASCADE,
    question_id uuid NOT NULL REFERENCES questions (id) ON DELETE RESTRICT,
    position integer NOT NULL,
    PRIMARY KEY (quiz_id, question_id)
);

CREATE TABLE quiz_attempts (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    quiz_id uuid NOT NULL REFERENCES quizzes (id) ON DELETE RESTRICT,
    student_id uuid NOT NULL REFERENCES users (id) ON DELETE RESTRICT,
    attempt_no integer NOT NULL,
    seed bigint NOT NULL,
    session_id uuid NOT NULL,
    status text NOT NULL CHECK (status IN ('in_progress', 'locked', 'submitted', 'void')),
    started_at timestamptz NOT NULL,
    deadline_at timestamptz NOT NULL,
    locked_at timestamptz,
    submitted_at timestamptz,
    submit_reason text CHECK (submit_reason IN ('student', 'timeout', 'teacher')),
    violation_count integer NOT NULL DEFAULT 0,
    strikes integer NOT NULL DEFAULT 0,
    last_violation_at timestamptz,
    score numeric(7, 2),
    needs_review boolean NOT NULL DEFAULT false,
    CONSTRAINT quiz_attempts_number_key UNIQUE (quiz_id, student_id, attempt_no)
);

CREATE UNIQUE INDEX quiz_attempts_single_open ON quiz_attempts (quiz_id, student_id) WHERE status IN ('in_progress', 'locked');
CREATE INDEX quiz_attempts_open_deadline_idx ON quiz_attempts (deadline_at) WHERE status IN ('in_progress', 'locked');
CREATE INDEX quiz_attempts_student_idx ON quiz_attempts (student_id);

CREATE TABLE attempt_items (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    attempt_id uuid NOT NULL REFERENCES quiz_attempts (id) ON DELETE CASCADE,
    position integer NOT NULL,
    question_id uuid NOT NULL REFERENCES questions (id) ON DELETE RESTRICT,
    snapshot jsonb NOT NULL,
    option_map jsonb NOT NULL,
    max_points integer NOT NULL,
    file_ids uuid[] NOT NULL DEFAULT '{}',
    CONSTRAINT attempt_items_position_key UNIQUE (attempt_id, position),
    CONSTRAINT attempt_items_question_key UNIQUE (attempt_id, question_id)
);

CREATE INDEX attempt_items_question_idx ON attempt_items (question_id);
CREATE INDEX attempt_items_files_idx ON attempt_items USING gin (file_ids);

CREATE TABLE attempt_answers (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    attempt_id uuid NOT NULL REFERENCES quiz_attempts (id) ON DELETE CASCADE,
    item_id uuid NOT NULL REFERENCES attempt_items (id) ON DELETE CASCADE,
    question_id uuid NOT NULL REFERENCES questions (id) ON DELETE RESTRICT,
    option_id uuid,
    essay_text text,
    revision integer NOT NULL,
    idempotency_key text NOT NULL,
    answered_at timestamptz NOT NULL,
    score numeric(7, 2),
    graded_by uuid REFERENCES users (id) ON DELETE RESTRICT,
    graded_at timestamptz,
    CONSTRAINT attempt_answers_item_key UNIQUE (item_id),
    CONSTRAINT attempt_answers_question_key UNIQUE (attempt_id, question_id)
);

CREATE TABLE exam_events (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    attempt_id uuid NOT NULL REFERENCES quiz_attempts (id) ON DELETE CASCADE,
    type text NOT NULL,
    counted boolean NOT NULL,
    server_time timestamptz NOT NULL,
    client_meta jsonb NOT NULL DEFAULT '{}'
);

CREATE INDEX exam_events_attempt_idx ON exam_events (attempt_id, server_time);
CREATE INDEX exam_events_time_idx ON exam_events (server_time);

-- +goose Down
DROP TABLE exam_events;
DROP TABLE attempt_answers;
DROP TABLE attempt_items;
DROP TABLE quiz_attempts;
DROP TABLE quiz_questions;
DROP TABLE quizzes;
DROP TABLE question_options;
DROP TABLE questions;
