package attendance

import (
	"context"

	"github.com/riverqueue/river"
)

type FinalizeArgs struct{}

func (FinalizeArgs) Kind() string { return "attendance.finalize" }

type FinalizeWorker struct {
	river.WorkerDefaults[FinalizeArgs]
	Service *Service
}

func (w *FinalizeWorker) Work(ctx context.Context, _ *river.Job[FinalizeArgs]) error {
	_, err := w.Service.FinalizeDue(ctx)
	return err
}
