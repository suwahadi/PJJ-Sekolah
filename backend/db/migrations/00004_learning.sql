-- +goose Up
CREATE TABLE files (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    object_key text NOT NULL,
    original_name text NOT NULL,
    extension text NOT NULL,
    mime text NOT NULL,
    size bigint NOT NULL CHECK (size >= 0),
    sha256 text NOT NULL,
    owner_id uuid NOT NULL REFERENCES users (id) ON DELETE RESTRICT,
    purpose text NOT NULL CHECK (purpose IN ('material', 'assignment', 'submission', 'question', 'branding')),
    attached_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT files_object_key_key UNIQUE (object_key)
);

CREATE INDEX files_unattached_idx ON files (created_at) WHERE attached_at IS NULL;

CREATE TABLE meetings (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    classroom_id uuid NOT NULL REFERENCES classrooms (id) ON DELETE RESTRICT,
    number integer NOT NULL CHECK (number > 0),
    title text NOT NULL,
    content text NOT NULL DEFAULT '',
    youtube_id text,
    status text NOT NULL CHECK (status IN ('draft', 'published')),
    publish_at timestamptz,
    created_by uuid NOT NULL REFERENCES users (id) ON DELETE RESTRICT,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT meetings_classroom_number_key UNIQUE (classroom_id, number),
    CONSTRAINT meetings_published_has_time CHECK (status = 'draft' OR publish_at IS NOT NULL)
);

CREATE TABLE meeting_attachments (
    meeting_id uuid NOT NULL REFERENCES meetings (id) ON DELETE CASCADE,
    file_id uuid NOT NULL REFERENCES files (id) ON DELETE RESTRICT,
    position integer NOT NULL,
    PRIMARY KEY (meeting_id, file_id)
);

CREATE INDEX meeting_attachments_file_idx ON meeting_attachments (file_id);

CREATE TABLE material_views (
    meeting_id uuid NOT NULL REFERENCES meetings (id) ON DELETE CASCADE,
    student_id uuid NOT NULL REFERENCES users (id) ON DELETE RESTRICT,
    first_viewed_at timestamptz NOT NULL,
    last_viewed_at timestamptz NOT NULL,
    view_count integer NOT NULL DEFAULT 1,
    PRIMARY KEY (meeting_id, student_id)
);

CREATE TABLE schedules (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    classroom_id uuid NOT NULL REFERENCES classrooms (id) ON DELETE RESTRICT,
    weekday smallint NOT NULL CHECK (weekday BETWEEN 1 AND 7),
    start_time time NOT NULL,
    end_time time NOT NULL,
    meeting_url text,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT schedules_time_range CHECK (end_time > start_time)
);

CREATE INDEX schedules_classroom_idx ON schedules (classroom_id);
CREATE INDEX schedules_weekday_idx ON schedules (weekday);

CREATE TABLE attendance_sessions (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    meeting_id uuid NOT NULL REFERENCES meetings (id) ON DELETE RESTRICT,
    classroom_id uuid NOT NULL REFERENCES classrooms (id) ON DELETE RESTRICT,
    opens_at timestamptz NOT NULL,
    closes_at timestamptz NOT NULL,
    finalized_at timestamptz,
    created_by uuid NOT NULL REFERENCES users (id) ON DELETE RESTRICT,
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT attendance_sessions_meeting_key UNIQUE (meeting_id),
    CONSTRAINT attendance_sessions_range CHECK (closes_at > opens_at)
);

CREATE INDEX attendance_sessions_pending_idx ON attendance_sessions (closes_at) WHERE finalized_at IS NULL;

CREATE TABLE attendance_records (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    session_id uuid NOT NULL REFERENCES attendance_sessions (id) ON DELETE RESTRICT,
    student_id uuid NOT NULL REFERENCES users (id) ON DELETE RESTRICT,
    status text NOT NULL CHECK (status IN ('present', 'excused', 'sick', 'absent')),
    source text NOT NULL CHECK (source IN ('self', 'teacher', 'system')),
    note text,
    recorded_at timestamptz NOT NULL,
    updated_by uuid REFERENCES users (id) ON DELETE RESTRICT,
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT attendance_records_session_student_key UNIQUE (session_id, student_id)
);

CREATE INDEX attendance_records_student_idx ON attendance_records (student_id);

CREATE TABLE assignments (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    classroom_id uuid NOT NULL REFERENCES classrooms (id) ON DELETE RESTRICT,
    title text NOT NULL,
    instructions text NOT NULL DEFAULT '',
    due_at timestamptz NOT NULL,
    max_score integer NOT NULL CHECK (max_score BETWEEN 1 AND 1000),
    submission_type text NOT NULL CHECK (submission_type IN ('file', 'text', 'both')),
    allowed_types text[] NOT NULL DEFAULT '{}',
    max_file_mb integer NOT NULL CHECK (max_file_mb > 0),
    max_files integer NOT NULL CHECK (max_files > 0),
    allow_late boolean NOT NULL DEFAULT true,
    status text NOT NULL CHECK (status IN ('draft', 'published')),
    publish_at timestamptz,
    created_by uuid NOT NULL REFERENCES users (id) ON DELETE RESTRICT,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT assignments_published_has_time CHECK (status = 'draft' OR publish_at IS NOT NULL)
);

CREATE INDEX assignments_classroom_idx ON assignments (classroom_id, due_at);

CREATE TABLE assignment_attachments (
    assignment_id uuid NOT NULL REFERENCES assignments (id) ON DELETE CASCADE,
    file_id uuid NOT NULL REFERENCES files (id) ON DELETE RESTRICT,
    position integer NOT NULL,
    PRIMARY KEY (assignment_id, file_id)
);

CREATE INDEX assignment_attachments_file_idx ON assignment_attachments (file_id);

CREATE TABLE submissions (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    assignment_id uuid NOT NULL REFERENCES assignments (id) ON DELETE RESTRICT,
    student_id uuid NOT NULL REFERENCES users (id) ON DELETE RESTRICT,
    version integer NOT NULL CHECK (version > 0),
    text_body text,
    is_current boolean NOT NULL DEFAULT true,
    is_late boolean NOT NULL,
    submitted_at timestamptz NOT NULL,
    idempotency_key text NOT NULL,
    score numeric(7, 2),
    feedback text,
    graded_at timestamptz,
    graded_by uuid REFERENCES users (id) ON DELETE RESTRICT,
    CONSTRAINT submissions_version_key UNIQUE (assignment_id, student_id, version),
    CONSTRAINT submissions_idempotency_key UNIQUE (student_id, idempotency_key)
);

CREATE UNIQUE INDEX submissions_current_key ON submissions (assignment_id, student_id) WHERE is_current;

CREATE TABLE submission_files (
    submission_id uuid NOT NULL REFERENCES submissions (id) ON DELETE CASCADE,
    file_id uuid NOT NULL REFERENCES files (id) ON DELETE RESTRICT,
    sha256 text NOT NULL,
    position integer NOT NULL,
    PRIMARY KEY (submission_id, file_id)
);

CREATE INDEX submission_files_sha256_idx ON submission_files (sha256);
CREATE INDEX submission_files_file_idx ON submission_files (file_id);

-- +goose Down
DROP TABLE submission_files;
DROP TABLE submissions;
DROP TABLE assignment_attachments;
DROP TABLE assignments;
DROP TABLE attendance_records;
DROP TABLE attendance_sessions;
DROP TABLE schedules;
DROP TABLE material_views;
DROP TABLE meeting_attachments;
DROP TABLE meetings;
DROP TABLE files;
