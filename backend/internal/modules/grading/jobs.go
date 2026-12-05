package grading

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/riverqueue/river"

	"pjj/internal/platform/config"
)

type RefreshArgs struct {
	ClassroomID uuid.UUID `json:"classroom_id"`
}

func (RefreshArgs) Kind() string { return "grading.refresh" }

type RefreshWorker struct {
	river.WorkerDefaults[RefreshArgs]
	Service *Service
}

func (w *RefreshWorker) Work(ctx context.Context, job *river.Job[RefreshArgs]) error {
	return w.Service.Refresh(ctx, job.Args.ClassroomID)
}

func (w *RefreshWorker) Timeout(*river.Job[RefreshArgs]) time.Duration { return config.LongJobTimeout }

type SnapshotArgs struct {
	ClassroomID uuid.UUID `json:"classroom_id"`
	LockedAt    time.Time `json:"locked_at"`
}

func (SnapshotArgs) Kind() string { return "grading.snapshot" }

func (SnapshotArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{UniqueOpts: river.UniqueOpts{ByArgs: true}}
}

type SnapshotWorker struct {
	river.WorkerDefaults[SnapshotArgs]
	Service *Service
}

func (w *SnapshotWorker) Work(ctx context.Context, job *river.Job[SnapshotArgs]) error {
	return w.Service.SnapshotClassroom(ctx, job.Args.ClassroomID, job.Args.LockedAt)
}

func (w *SnapshotWorker) Timeout(*river.Job[SnapshotArgs]) time.Duration {
	return config.LongJobTimeout
}
