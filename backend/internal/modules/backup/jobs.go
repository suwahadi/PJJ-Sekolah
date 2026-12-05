package backup

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/riverqueue/river"

	"pjj/internal/platform/config"
)

type RunArgs struct {
	BackupID uuid.UUID `json:"backup_id"`
}

func (RunArgs) Kind() string { return "backup.run" }

func (RunArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{MaxAttempts: config.BackupJobAttempts}
}

type RunWorker struct {
	river.WorkerDefaults[RunArgs]
	Service *Service
}

func (w *RunWorker) Timeout(*river.Job[RunArgs]) time.Duration { return config.BackupJobTimeout }

func (w *RunWorker) Work(ctx context.Context, job *river.Job[RunArgs]) error {
	return w.Service.Run(ctx, job.Args.BackupID)
}

type RestoreArgs struct {
	BackupID    uuid.UUID `json:"backup_id"`
	RequestedBy uuid.UUID `json:"requested_by"`
	Maintenance bool      `json:"maintenance"`
}

func (RestoreArgs) Kind() string { return "backup.restore" }

func (RestoreArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{MaxAttempts: 1}
}

type RestoreWorker struct {
	river.WorkerDefaults[RestoreArgs]
	Service *Service
}

func (w *RestoreWorker) Timeout(*river.Job[RestoreArgs]) time.Duration {
	return config.BackupJobTimeout
}

func (w *RestoreWorker) Work(ctx context.Context, job *river.Job[RestoreArgs]) error {
	return w.Service.RunRestore(ctx, RestoreRequest(job.Args))
}

type ScheduleArgs struct{}

func (ScheduleArgs) Kind() string { return "backup.schedule" }

type ScheduleWorker struct {
	river.WorkerDefaults[ScheduleArgs]
	Service *Service
}

func (w *ScheduleWorker) Work(ctx context.Context, _ *river.Job[ScheduleArgs]) error {
	return w.Service.Schedule(ctx)
}

type RemindArgs struct{}

func (RemindArgs) Kind() string { return "backup.remind" }

type RemindWorker struct {
	river.WorkerDefaults[RemindArgs]
	Service *Service
}

func (w *RemindWorker) Work(ctx context.Context, _ *river.Job[RemindArgs]) error {
	return w.Service.Remind(ctx)
}

type RecoverArgs struct{}

func (RecoverArgs) Kind() string { return "backup.recover" }

type RecoverWorker struct {
	river.WorkerDefaults[RecoverArgs]
	Service *Service
}

func (w *RecoverWorker) Work(ctx context.Context, _ *river.Job[RecoverArgs]) error {
	_, err := w.Service.Recover(ctx)
	return err
}
