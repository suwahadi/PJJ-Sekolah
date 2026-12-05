-- +goose Up
ALTER TABLE files
    ADD COLUMN backend text NOT NULL DEFAULT 'local' CHECK (backend IN ('local', 'external'));

CREATE INDEX files_backend_idx ON files (backend, id);

-- +goose Down
DROP INDEX files_backend_idx;
ALTER TABLE files DROP COLUMN backend;
