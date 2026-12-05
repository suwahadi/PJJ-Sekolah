-- +goose Up
ALTER TABLE classrooms ADD COLUMN grades_snapshot_at timestamptz;

UPDATE classrooms r
SET grades_snapshot_at = s.grades_locked_at
FROM semesters s
WHERE s.id = r.semester_id AND s.grades_locked_at IS NOT NULL AND r.grades_snapshot_at IS NULL;

-- +goose Down
ALTER TABLE classrooms DROP COLUMN grades_snapshot_at;
