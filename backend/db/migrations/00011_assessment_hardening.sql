-- +goose Up
CREATE INDEX attendance_sessions_classroom_idx ON attendance_sessions (classroom_id, opens_at);
ALTER TABLE attempt_items ALTER COLUMN id SET DEFAULT uuidv7();

-- +goose Down
ALTER TABLE attempt_items ALTER COLUMN id SET DEFAULT gen_random_uuid();
DROP INDEX attendance_sessions_classroom_idx;
