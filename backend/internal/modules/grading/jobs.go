package grading

import (
	"context"

	"github.com/google/uuid"
	"github.com/riverqueue/river"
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
