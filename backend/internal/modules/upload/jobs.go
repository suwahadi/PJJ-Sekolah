package upload

import (
	"context"
	"time"

	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"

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

type MigrateObjectsArgs struct{}

func (MigrateObjectsArgs) Kind() string { return "storage.migrate_objects" }

func (MigrateObjectsArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{UniqueOpts: river.UniqueOpts{ByState: []rivertype.JobState{
		rivertype.JobStateAvailable, rivertype.JobStatePending, rivertype.JobStateRetryable,
		rivertype.JobStateRunning, rivertype.JobStateScheduled,
	}}}
}

type MigrateObjectsWorker struct {
	river.WorkerDefaults[MigrateObjectsArgs]
	Service *Service
}

func (w *MigrateObjectsWorker) Work(ctx context.Context, _ *river.Job[MigrateObjectsArgs]) error {
	_, more, err := w.Service.MigrateObjects(ctx)
	if err != nil {
		return err
	}
	if more {
		return river.JobSnooze(time.Second)
	}
	return nil
}

func (w *MigrateObjectsWorker) Timeout(*river.Job[MigrateObjectsArgs]) time.Duration {
	return config.ObjectMigrationBudget + time.Minute
}

type ReconcileBucketArgs struct{}

func (ReconcileBucketArgs) Kind() string { return "upload.reconcile_bucket" }

type ReconcileBucketWorker struct {
	river.WorkerDefaults[ReconcileBucketArgs]
	Service *Service
}

func (w *ReconcileBucketWorker) Work(ctx context.Context, _ *river.Job[ReconcileBucketArgs]) error {
	_, err := w.Service.ReconcileBucket(ctx)
	return err
}

func (w *ReconcileBucketWorker) Timeout(*river.Job[ReconcileBucketArgs]) time.Duration {
	return config.ObjectReconcileTimeout
}
