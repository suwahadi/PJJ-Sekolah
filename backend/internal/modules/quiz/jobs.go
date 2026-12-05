package quiz

import (
	"context"

	"github.com/google/uuid"
	"github.com/riverqueue/river"

	"pjj/internal/platform/config"
)

type AutoSubmitArgs struct {
	AttemptID uuid.UUID `json:"attempt_id"`
}

func (AutoSubmitArgs) Kind() string { return "quiz.auto_submit" }

func (AutoSubmitArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{Queue: config.QueueCritical}
}

type AutoSubmitWorker struct {
	river.WorkerDefaults[AutoSubmitArgs]
	Service *Service
}

func (w *AutoSubmitWorker) Work(ctx context.Context, job *river.Job[AutoSubmitArgs]) error {
	wait, err := w.Service.AutoSubmit(ctx, job.Args.AttemptID)
	if err != nil || wait <= 0 {
		return err
	}
	return river.JobSnooze(wait)
}

type SweepArgs struct{}

func (SweepArgs) Kind() string { return "quiz.sweep_overdue" }

func (SweepArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{Queue: config.QueueCritical}
}

type SweepWorker struct {
	river.WorkerDefaults[SweepArgs]
	Service *Service
}

func (w *SweepWorker) Work(ctx context.Context, _ *river.Job[SweepArgs]) error {
	_, err := w.Service.SweepOverdue(ctx)
	return err
}

type PurgeEventsArgs struct{}

func (PurgeEventsArgs) Kind() string { return "quiz.purge_events" }

type PurgeEventsWorker struct {
	river.WorkerDefaults[PurgeEventsArgs]
	Service *Service
}

func (w *PurgeEventsWorker) Work(ctx context.Context, _ *river.Job[PurgeEventsArgs]) error {
	_, err := w.Service.PurgeEvents(ctx)
	return err
}
