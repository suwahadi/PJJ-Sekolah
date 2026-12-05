package attendance

import (
	"context"

	"github.com/riverqueue/river"

	"pjj/internal/platform/config"
)

type FinalizeArgs struct{}

func (FinalizeArgs) Kind() string { return "attendance.finalize" }

func (FinalizeArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{Queue: config.QueueCritical}
}

type FinalizeWorker struct {
	river.WorkerDefaults[FinalizeArgs]
	Service *Service
}

func (w *FinalizeWorker) Work(ctx context.Context, _ *river.Job[FinalizeArgs]) error {
	_, err := w.Service.FinalizeDue(ctx)
	return err
}
