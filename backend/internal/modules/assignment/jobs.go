package assignment

import (
	"context"
	"time"

	"github.com/riverqueue/river"

	"pjj/internal/platform/config"
)

type PurgeFilesArgs struct{}

func (PurgeFilesArgs) Kind() string { return "assignment.purge_submission_files" }

type PurgeFilesWorker struct {
	river.WorkerDefaults[PurgeFilesArgs]
	Service *Service
}

func (w *PurgeFilesWorker) Work(ctx context.Context, _ *river.Job[PurgeFilesArgs]) error {
	_, err := w.Service.PurgeExpiredFiles(ctx)
	return err
}

func (w *PurgeFilesWorker) Timeout(*river.Job[PurgeFilesArgs]) time.Duration {
	return config.FilePurgeBudget + time.Minute
}
