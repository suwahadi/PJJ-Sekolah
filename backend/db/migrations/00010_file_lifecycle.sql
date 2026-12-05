-- +goose Up
ALTER TABLE files
    ADD COLUMN last_claimed_at timestamptz,
    ADD COLUMN purging_at timestamptz;

UPDATE files SET last_claimed_at = attached_at WHERE attached_at IS NOT NULL;

CREATE INDEX files_detached_candidates_idx ON files (last_claimed_at) WHERE attached_at IS NOT NULL AND purging_at IS NULL;
CREATE INDEX files_purging_idx ON files (purging_at) WHERE purging_at IS NOT NULL;

-- +goose Down
DROP INDEX files_purging_idx;
DROP INDEX files_detached_candidates_idx;
ALTER TABLE files DROP COLUMN purging_at, DROP COLUMN last_claimed_at;
