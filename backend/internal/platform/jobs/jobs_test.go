package jobs_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/riverqueue/river"

	"pjj/internal/modules/attendance"
	"pjj/internal/modules/grading"
	"pjj/internal/modules/notification"
	"pjj/internal/modules/quiz"
	"pjj/internal/platform/config"
	"pjj/internal/platform/database"
	"pjj/internal/platform/jobs"
	"pjj/internal/platform/testkit"
)

type queuedArgs interface {
	river.JobArgs
	InsertOpts() river.InsertOpts
}

func TestTimeCriticalJobsUseDedicatedQueues(t *testing.T) {
	cases := map[queuedArgs]string{
		quiz.AutoSubmitArgs{}:     config.QueueCritical,
		quiz.SweepArgs{}:          config.QueueCritical,
		attendance.FinalizeArgs{}: config.QueueCritical,
		notification.PushArgs{}:   config.QueuePush,
	}
	for args, queue := range cases {
		if got := args.InsertOpts().Queue; got != queue {
			t.Errorf("%s queue = %q, want %q", args.Kind(), got, queue)
		}
	}
}

type noopArgs struct{}

func (noopArgs) Kind() string { return "test.noop" }

type noopWorker struct {
	river.WorkerDefaults[noopArgs]
}

func (noopWorker) Work(context.Context, *river.Job[noopArgs]) error { return nil }

func queuedNoops(t *testing.T, db *database.DB) int {
	t.Helper()
	var count int
	if err := db.Pool().QueryRow(context.Background(), "SELECT count(*) FROM river.river_job WHERE kind = 'test.noop'").Scan(&count); err != nil {
		t.Fatal(err)
	}
	return count
}

func TestEnqueueManyFollowsTheTransaction(t *testing.T) {
	db := testkit.DB(t)
	client, err := jobs.NewInserter(db, testkit.Logger())
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	batch := []river.JobArgs{noopArgs{}, noopArgs{}}
	rollback := errors.New("rollback")
	err = db.InTx(ctx, func(ctx context.Context) error {
		if err := client.EnqueueMany(ctx, batch); err != nil {
			return err
		}
		return rollback
	})
	if !errors.Is(err, rollback) || queuedNoops(t, db) != 0 {
		t.Fatalf("jobs must roll back with the transaction, got %v", err)
	}
	if err := db.InTx(ctx, func(ctx context.Context) error { return client.EnqueueMany(ctx, batch) }); err != nil {
		t.Fatal(err)
	}
	if got := queuedNoops(t, db); got != len(batch) {
		t.Fatalf("expected %d committed jobs, got %d", len(batch), got)
	}
}

func TestWorkerClientAcceptsQueueConfig(t *testing.T) {
	workers := river.NewWorkers()
	river.AddWorker(workers, &noopWorker{})
	periodic := []jobs.Periodic{{Every: time.Hour, Args: noopArgs{}}}
	if _, err := jobs.NewWorker(testkit.DB(t), workers, periodic, testkit.Logger()); err != nil {
		t.Fatal(err)
	}
}

func TestSnapshotJobsAreUniquePerLock(t *testing.T) {
	db := testkit.DB(t)
	client, err := jobs.NewInserter(db, testkit.Logger())
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	classroomID := uuid.New()
	firstLock := time.Date(2026, 12, 1, 3, 0, 0, 0, time.UTC)
	batch := []river.JobArgs{grading.SnapshotArgs{ClassroomID: classroomID, LockedAt: firstLock}}
	for range 2 {
		if err := db.InTx(ctx, func(ctx context.Context) error { return client.EnqueueMany(ctx, batch) }); err != nil {
			t.Fatal(err)
		}
	}
	if err := client.EnqueueMany(ctx, []river.JobArgs{grading.SnapshotArgs{ClassroomID: classroomID, LockedAt: firstLock.Add(time.Hour)}}); err != nil {
		t.Fatal(err)
	}
	var count int
	if err := db.Pool().QueryRow(ctx, "SELECT count(*) FROM river.river_job WHERE kind = 'grading.snapshot'").Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 2 {
		t.Fatalf("one snapshot job per classroom and lock, got %d", count)
	}
}
