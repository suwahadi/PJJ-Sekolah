-- +goose Up
CREATE TABLE announcements (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    title text NOT NULL,
    body text NOT NULL,
    audience text NOT NULL CHECK (audience IN ('all', 'teachers', 'students', 'classes', 'classrooms')),
    pinned boolean NOT NULL DEFAULT false,
    visible_from timestamptz NOT NULL,
    visible_until timestamptz,
    created_by uuid NOT NULL REFERENCES users (id) ON DELETE RESTRICT,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT announcements_window CHECK (visible_until IS NULL OR visible_until > visible_from)
);

CREATE INDEX announcements_visible_idx ON announcements (visible_from, visible_until);
CREATE INDEX announcements_author_idx ON announcements (created_by);

CREATE TABLE announcement_targets (
    announcement_id uuid NOT NULL REFERENCES announcements (id) ON DELETE CASCADE,
    class_id uuid REFERENCES classes (id) ON DELETE CASCADE,
    classroom_id uuid REFERENCES classrooms (id) ON DELETE CASCADE,
    CONSTRAINT announcement_targets_one CHECK ((class_id IS NULL) <> (classroom_id IS NULL))
);

CREATE UNIQUE INDEX announcement_targets_class_key ON announcement_targets (announcement_id, class_id) WHERE class_id IS NOT NULL;
CREATE UNIQUE INDEX announcement_targets_classroom_key ON announcement_targets (announcement_id, classroom_id) WHERE classroom_id IS NOT NULL;
CREATE INDEX announcement_targets_class_idx ON announcement_targets (class_id) WHERE class_id IS NOT NULL;
CREATE INDEX announcement_targets_classroom_idx ON announcement_targets (classroom_id) WHERE classroom_id IS NOT NULL;

CREATE TABLE discussion_threads (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    classroom_id uuid NOT NULL REFERENCES classrooms (id) ON DELETE RESTRICT,
    author_id uuid NOT NULL REFERENCES users (id) ON DELETE RESTRICT,
    title text NOT NULL,
    body text NOT NULL,
    pinned boolean NOT NULL DEFAULT false,
    created_at timestamptz NOT NULL DEFAULT now(),
    deleted_at timestamptz,
    deleted_by uuid REFERENCES users (id) ON DELETE RESTRICT
);

CREATE INDEX discussion_threads_classroom_idx ON discussion_threads (classroom_id, id DESC) WHERE deleted_at IS NULL;

CREATE TABLE discussion_posts (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    thread_id uuid NOT NULL REFERENCES discussion_threads (id) ON DELETE CASCADE,
    author_id uuid NOT NULL REFERENCES users (id) ON DELETE RESTRICT,
    body text NOT NULL,
    pinned boolean NOT NULL DEFAULT false,
    created_at timestamptz NOT NULL DEFAULT now(),
    deleted_at timestamptz,
    deleted_by uuid REFERENCES users (id) ON DELETE RESTRICT
);

CREATE INDEX discussion_posts_thread_idx ON discussion_posts (thread_id, id) WHERE deleted_at IS NULL;

-- +goose Down
DROP TABLE discussion_posts;
DROP TABLE discussion_threads;
DROP TABLE announcement_targets;
DROP TABLE announcements;
