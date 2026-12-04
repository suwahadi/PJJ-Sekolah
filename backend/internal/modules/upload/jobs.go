package upload

import (
	"context"

	"github.com/riverqueue/river"
)

type PurgeOrphansArgs struct{}

func (PurgeOrphansArgs) Kind() string { return "upload.purge_orphans" }

type PurgeOrphansWorker struct {
	river.WorkerDefaults[PurgeOrphansArgs]
	Service *Service
}

func (w *PurgeOrphansWorker) Work(ctx context.Context, _ *river.Job[PurgeOrphansArgs]) error {
	_, err := w.Service.PurgeOrphans(ctx)
	return err
}
