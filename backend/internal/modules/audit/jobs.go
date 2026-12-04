package audit

import (
	"context"

	"github.com/riverqueue/river"
)

type MaintenanceArgs struct{}

func (MaintenanceArgs) Kind() string { return "audit.maintenance" }

type MaintenanceWorker struct {
	river.WorkerDefaults[MaintenanceArgs]
	Service       *Service
	RetentionDays func(ctx context.Context) int
}

func (w *MaintenanceWorker) Work(ctx context.Context, _ *river.Job[MaintenanceArgs]) error {
	_, err := w.Service.Maintain(ctx, w.RetentionDays(ctx))
	return err
}
