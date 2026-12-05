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
