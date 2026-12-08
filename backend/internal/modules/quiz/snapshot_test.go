package quiz_test

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"pjj/internal/modules/quiz"
	"pjj/internal/platform/testkit"
)

func TestAttemptsShareQuestionSnapshots(t *testing.T) {
	f := setup(t, 3)
	ctx := context.Background()
	q := f.quiz(t, func(in *quiz.Input) { in.ShuffleQuestions, in.ShuffleOptions = false, false })
	pool := f.env.DB.Pool()

	var attemptIDs []uuid.UUID
	for _, student := range f.students {
		attempt, err := f.env.Quizzes.Start(ctx, student, q.ID)
		if err != nil {
			t.Fatal(err)
		}
		attemptIDs = append(attemptIDs, attempt.ID)
	}

	var items, snapshots, inline int
	if err := pool.QueryRow(ctx, `
		SELECT count(*), count(DISTINCT i.snapshot_id), count(*) FILTER (WHERE i.snapshot IS NOT NULL)
		FROM attempt_items i JOIN quiz_attempts a ON a.id = i.attempt_id WHERE a.quiz_id = $1`, q.ID).Scan(&items, &snapshots, &inline); err != nil {
		t.Fatal(err)
	}
	if items != 9 || snapshots != 3 || inline != 0 {
		t.Fatalf("identical questions must share one snapshot: items %d, snapshots %d, inline %d", items, snapshots, inline)
	}

	view, err := f.env.Quizzes.View(ctx, f.students[0], attemptIDs[0])
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `
		UPDATE attempt_items i SET snapshot = qs.snapshot, snapshot_id = NULL
		FROM question_snapshots qs WHERE qs.id = i.snapshot_id AND i.attempt_id = $1`, attemptIDs[0]); err != nil {
		t.Fatal(err)
	}
	legacy, err := f.env.Quizzes.View(ctx, f.students[0], attemptIDs[0])
	if err != nil {
		t.Fatal(err)
	}
	if len(legacy.Items) != len(view.Items) {
		t.Fatalf("legacy items must still load: %d vs %d", len(legacy.Items), len(view.Items))
	}
	for i := range view.Items {
		if legacy.Items[i].Snapshot.Body != view.Items[i].Snapshot.Body || len(legacy.Items[i].Snapshot.Options) != len(view.Items[i].Snapshot.Options) {
			t.Fatalf("legacy item %d differs: %+v vs %+v", i, legacy.Items[i].Snapshot, view.Items[i].Snapshot)
		}
	}
}

func TestQuestionSnapshotMigrationRoundTrip(t *testing.T) {
	f := setup(t, 3)
	ctx := context.Background()
	q := f.quiz(t, func(in *quiz.Input) { in.ShuffleQuestions, in.ShuffleOptions = false, false })
	for _, student := range f.students {
		if _, err := f.env.Quizzes.Start(ctx, student, q.ID); err != nil {
			t.Fatal(err)
		}
	}
	db := f.env.DB
	const snapshotMigration = 13
	for {
		version, err := db.SchemaVersion(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if version < snapshotMigration {
			break
		}
		if err := db.MigrateDown(ctx, testkit.Logger()); err != nil {
			t.Fatal(err)
		}
	}
	var inline int
	if err := db.Pool().QueryRow(ctx, "SELECT count(*) FROM attempt_items WHERE snapshot IS NOT NULL").Scan(&inline); err != nil {
		t.Fatal(err)
	}
	if inline != 9 {
		t.Fatalf("rolling back must restore inline snapshots, got %d", inline)
	}
	if err := db.MigrateUp(ctx, testkit.Logger()); err != nil {
		t.Fatal(err)
	}
	var linked, distinct, stored int
	if err := db.Pool().QueryRow(ctx, `
		SELECT count(*) FILTER (WHERE snapshot_id IS NOT NULL AND snapshot IS NULL), count(DISTINCT snapshot_id),
			(SELECT count(*) FROM question_snapshots)
		FROM attempt_items`).Scan(&linked, &distinct, &stored); err != nil {
		t.Fatal(err)
	}
	if linked != 9 || distinct != 3 || stored != 3 {
		t.Fatalf("backfill must link every item to a shared snapshot: linked %d, distinct %d, stored %d", linked, distinct, stored)
	}
}
