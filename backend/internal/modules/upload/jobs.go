package upload

import (
	"context"
	"time"

	"github.com/riverqueue/river"

	"pjj/internal/platform/config"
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

type PurgeDetachedArgs struct{}

func (PurgeDetachedArgs) Kind() string { return "upload.purge_detached" }

type PurgeDetachedWorker struct {
	river.WorkerDefaults[PurgeDetachedArgs]
	Service *Service
}

func (w *PurgeDetachedWorker) Work(ctx context.Context, _ *river.Job[PurgeDetachedArgs]) error {
	_, err := w.Service.PurgeDetached(ctx)
	return err
}

func (w *PurgeDetachedWorker) Timeout(*river.Job[PurgeDetachedArgs]) time.Duration {
	return config.FilePurgeBudget + time.Minute
}

func (w *PurgeOrphansWorker) Timeout(*river.Job[PurgeOrphansArgs]) time.Duration {
	return config.FilePurgeBudget + time.Minute
}
