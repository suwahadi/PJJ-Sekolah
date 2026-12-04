-- +goose Up
CREATE TABLE backups (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    kind text NOT NULL CHECK (kind IN ('scheduled', 'manual')),
    status text NOT NULL CHECK (status IN ('pending', 'running', 'succeeded', 'failed')),
    include_files boolean NOT NULL,
    scheduled_for timestamptz,
    requested_by uuid REFERENCES users (id) ON DELETE SET NULL,
    file_name text,
    size_bytes bigint,
    checksum text,
    object_count integer,
    schema_version bigint,
    app_version text,
    error_code text,
    created_at timestamptz NOT NULL,
    started_at timestamptz,
    finished_at timestamptz,
    downloaded_at timestamptz,
    restore_status text CHECK (restore_status IN ('pending', 'running', 'succeeded', 'failed')),
    restore_requested_by uuid REFERENCES users (id) ON DELETE SET NULL,
    restore_requested_at timestamptz,
    restore_finished_at timestamptz,
    restore_error text,
    CONSTRAINT backups_scheduled_for_key UNIQUE (scheduled_for)
);

CREATE INDEX backups_status_idx ON backups (status, created_at DESC);

-- +goose Down
DROP TABLE backups;
