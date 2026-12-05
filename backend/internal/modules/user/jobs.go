package user

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/riverqueue/river"

	"pjj/internal/platform/config"
)

type ImportCommitArgs struct {
	ImportID uuid.UUID `json:"import_id"`
}

func (ImportCommitArgs) Kind() string { return "user.import_commit" }

func (ImportCommitArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{UniqueOpts: river.UniqueOpts{ByArgs: true}}
}

type ImportCommitWorker struct {
	river.WorkerDefaults[ImportCommitArgs]
	Service *Service
}

func (w *ImportCommitWorker) Timeout(*river.Job[ImportCommitArgs]) time.Duration {
	return config.LongJobTimeout
}

func (w *ImportCommitWorker) Work(ctx context.Context, job *river.Job[ImportCommitArgs]) error {
	return w.Service.RunImport(ctx, job.Args.ImportID)
}

type PurgeImportsArgs struct{}

func (PurgeImportsArgs) Kind() string { return "user.purge_imports" }

type PurgeImportsWorker struct {
	river.WorkerDefaults[PurgeImportsArgs]
	Service *Service
}

func (w *PurgeImportsWorker) Work(ctx context.Context, _ *river.Job[PurgeImportsArgs]) error {
	_, err := w.Service.PurgeImports(ctx)
	return err
}

type RecoverImportsArgs struct{}

func (RecoverImportsArgs) Kind() string { return "user.recover_imports" }

type RecoverImportsWorker struct {
	river.WorkerDefaults[RecoverImportsArgs]
	Service *Service
}

func (w *RecoverImportsWorker) Work(ctx context.Context, _ *river.Job[RecoverImportsArgs]) error {
	_, err := w.Service.RecoverStuckImports(ctx)
	return err
}
