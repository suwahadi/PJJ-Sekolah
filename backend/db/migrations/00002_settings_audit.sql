-- +goose Up
CREATE TABLE settings (
    key text PRIMARY KEY,
    value jsonb NOT NULL,
    is_secret boolean NOT NULL DEFAULT false,
    updated_by uuid REFERENCES users (id) ON DELETE RESTRICT,
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE audit_logs (
    id uuid NOT NULL DEFAULT uuidv7(),
    created_at timestamptz NOT NULL DEFAULT now(),
    actor_id uuid,
    actor_role text NOT NULL,
    action text NOT NULL,
    entity text NOT NULL,
    entity_id text NOT NULL,
    before jsonb,
    after jsonb,
    reason text,
    ip text NOT NULL,
    user_agent text NOT NULL,
    PRIMARY KEY (id, created_at)
) PARTITION BY RANGE (created_at);

CREATE TABLE audit_logs_default PARTITION OF audit_logs DEFAULT;

CREATE INDEX audit_logs_entity_idx ON audit_logs (entity, entity_id, created_at);
CREATE INDEX audit_logs_actor_idx ON audit_logs (actor_id, created_at);
CREATE INDEX audit_logs_created_idx ON audit_logs (created_at, id);

-- +goose StatementBegin
CREATE FUNCTION audit_logs_block_update() RETURNS trigger AS $$
BEGIN
    RAISE EXCEPTION 'audit_logs rows are immutable';
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

CREATE TRIGGER audit_logs_immutable BEFORE UPDATE ON audit_logs
    FOR EACH ROW EXECUTE FUNCTION audit_logs_block_update();

-- +goose StatementBegin
CREATE FUNCTION ensure_audit_partition(month_start date) RETURNS void AS $$
DECLARE
    partition_name text := format('audit_logs_%s', to_char(month_start, 'YYYYMM'));
    range_end date := (month_start + interval '1 month')::date;
BEGIN
    IF to_regclass(partition_name) IS NULL THEN
        EXECUTE format(
            'CREATE TABLE %I PARTITION OF audit_logs FOR VALUES FROM (%L) TO (%L)',
            partition_name, month_start, range_end
        );
    END IF;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

SELECT ensure_audit_partition(date_trunc('month', now())::date);
SELECT ensure_audit_partition((date_trunc('month', now()) + interval '1 month')::date);

-- +goose Down
DROP TABLE audit_logs;
DROP FUNCTION ensure_audit_partition(date);
DROP FUNCTION audit_logs_block_update();
DROP TABLE settings;
