-- +goose Up
CREATE TABLE question_snapshots (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    sha256 bytea NOT NULL,
    snapshot jsonb NOT NULL,
    CONSTRAINT question_snapshots_sha256_key UNIQUE (sha256)
);

ALTER TABLE attempt_items ADD COLUMN snapshot_id uuid REFERENCES question_snapshots (id) ON DELETE RESTRICT;
ALTER TABLE attempt_items ALTER COLUMN snapshot DROP NOT NULL;
ALTER TABLE attempt_items ADD CONSTRAINT attempt_items_snapshot_present CHECK (snapshot_id IS NOT NULL OR snapshot IS NOT NULL);

INSERT INTO question_snapshots (sha256, snapshot)
SELECT DISTINCT ON (hash) hash, snapshot
FROM (
    SELECT sha256(convert_to(snapshot::text, 'UTF8')) AS hash, snapshot
    FROM attempt_items
    WHERE snapshot_id IS NULL AND snapshot IS NOT NULL
) legacy
ORDER BY hash
ON CONFLICT (sha256) DO NOTHING;

UPDATE attempt_items i
SET snapshot_id = q.id, snapshot = NULL
FROM question_snapshots q
WHERE i.snapshot_id IS NULL AND i.snapshot IS NOT NULL
  AND q.sha256 = sha256(convert_to(i.snapshot::text, 'UTF8'));

CREATE INDEX attempt_items_snapshot_idx ON attempt_items (snapshot_id);

-- +goose Down
UPDATE attempt_items i
SET snapshot = q.snapshot
FROM question_snapshots q
WHERE i.snapshot_id = q.id AND i.snapshot IS NULL;

ALTER TABLE attempt_items DROP CONSTRAINT attempt_items_snapshot_present;
ALTER TABLE attempt_items ALTER COLUMN snapshot SET NOT NULL;
ALTER TABLE attempt_items DROP COLUMN snapshot_id;
DROP TABLE question_snapshots;
