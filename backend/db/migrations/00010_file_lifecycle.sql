-- +goose Up
ALTER TABLE files
    ADD COLUMN last_claimed_at timestamptz,
    ADD COLUMN purging_at timestamptz;

UPDATE files SET last_claimed_at = attached_at WHERE attached_at IS NOT NULL;

CREATE INDEX files_detached_candidates_idx ON files (last_claimed_at) WHERE attached_at IS NOT NULL AND purging_at IS NULL;
CREATE INDEX files_purging_idx ON files (purging_at) WHERE purging_at IS NOT NULL;

ALTER TABLE import_jobs ADD COLUMN committing_at timestamptz;

-- +goose StatementBegin
CREATE FUNCTION drop_audit_partitions_before(cutoff timestamptz) RETURNS bigint AS $$
DECLARE
    partition record;
    partition_rows bigint;
    dropped bigint := 0;
BEGIN
    PERFORM set_config('lock_timeout', '5s', true);
    FOR partition IN
        SELECT c.relname
        FROM pg_inherits i
        JOIN pg_class c ON c.oid = i.inhrelid
        WHERE i.inhparent = 'audit_logs'::regclass AND c.relname ~ '^audit_logs_[0-9]{6}$'
    LOOP
        IF (to_date(right(partition.relname, 6), 'YYYYMM') + interval '1 month') <= cutoff THEN
            EXECUTE format('SELECT count(*) FROM %I', partition.relname) INTO partition_rows;
            EXECUTE format('DROP TABLE %I', partition.relname);
            dropped := dropped + partition_rows;
        END IF;
    END LOOP;
    RETURN dropped;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

-- +goose Down
DROP FUNCTION drop_audit_partitions_before(timestamptz);
ALTER TABLE import_jobs DROP COLUMN committing_at;
DROP INDEX files_purging_idx;
DROP INDEX files_detached_candidates_idx;
ALTER TABLE files DROP COLUMN purging_at, DROP COLUMN last_claimed_at;
