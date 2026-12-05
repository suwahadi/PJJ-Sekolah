package app

import (
	"context"
	"time"

	"github.com/riverqueue/river"

	"pjj/internal/modules/assignment"
	"pjj/internal/modules/attendance"
	"pjj/internal/modules/audit"
	"pjj/internal/modules/auth"
	"pjj/internal/modules/backup"
	"pjj/internal/modules/grading"
	"pjj/internal/modules/notification"
	"pjj/internal/modules/quiz"
	"pjj/internal/modules/setting"
	"pjj/internal/modules/upload"
	"pjj/internal/modules/user"
	"pjj/internal/platform/config"
	"pjj/internal/platform/jobs"
	"pjj/internal/platform/mailer"
)

func (c *Container) registerWorkers(workers *river.Workers) {
	river.AddWorker(workers, &mailer.SendWorker{Mailer: c.Mailer})
	river.AddWorker(workers, &audit.MaintenanceWorker{
		Service:       c.Audit,
		RetentionDays: func(ctx context.Context) int { return c.Settings.Int(ctx, setting.KeyRetentionAuditDays) },
	})
	river.AddWorker(workers, &auth.PurgeSessionsWorker{Service: c.Auth})
	river.AddWorker(workers, &user.ImportCommitWorker{Service: c.Users})
	river.AddWorker(workers, &user.PurgeImportsWorker{Service: c.Users})
	river.AddWorker(workers, &user.RecoverImportsWorker{Service: c.Users})
	river.AddWorker(workers, &upload.PurgeOrphansWorker{Service: c.Uploads})
	river.AddWorker(workers, &upload.PurgeDetachedWorker{Service: c.Uploads})
	river.AddWorker(workers, &upload.MigrateObjectsWorker{Service: c.Uploads})
	river.AddWorker(workers, &upload.ReconcileBucketWorker{Service: c.Uploads})
	river.AddWorker(workers, &assignment.PurgeFilesWorker{Service: c.Assignments})
	river.AddWorker(workers, &attendance.FinalizeWorker{Service: c.Attendance})
	river.AddWorker(workers, &grading.RefreshWorker{Service: c.Grading})
	river.AddWorker(workers, &grading.SnapshotWorker{Service: c.Grading})
	river.AddWorker(workers, &quiz.AutoSubmitWorker{Service: c.Quizzes})
	river.AddWorker(workers, &quiz.SweepWorker{Service: c.Quizzes})
	river.AddWorker(workers, &quiz.PurgeEventsWorker{Service: c.Quizzes})
	river.AddWorker(workers, &notification.FanoutWorker{Service: c.Notifications})
	river.AddWorker(workers, &notification.PushWorker{Service: c.Notifications})
	river.AddWorker(workers, &notification.PurgeWorker{Service: c.Notifications})
	river.AddWorker(workers, &notification.DigestWorker{Service: c.Notifications})
	river.AddWorker(workers, &backup.RunWorker{Service: c.Backups})
	river.AddWorker(workers, &backup.RestoreWorker{Service: c.Backups})
	river.AddWorker(workers, &backup.ScheduleWorker{Service: c.Backups})
	river.AddWorker(workers, &backup.RemindWorker{Service: c.Backups})
	river.AddWorker(workers, &backup.RecoverWorker{Service: c.Backups})
}

func (c *Container) periodicJobs() []jobs.Periodic {
	return []jobs.Periodic{
		{Every: 6 * time.Hour, Args: audit.MaintenanceArgs{}, RunOnStart: true},
		{Every: time.Hour, Args: auth.PurgeSessionsArgs{}},
		{Every: 24 * time.Hour, Args: user.PurgeImportsArgs{}},
		{Every: config.LongJobTimeout, Args: user.RecoverImportsArgs{}, RunOnStart: true},
		{Every: time.Hour, Args: upload.PurgeOrphansArgs{}},
		{Every: 24 * time.Hour, Args: upload.PurgeDetachedArgs{}},
		{Every: config.ObjectMigrationCheck, Args: upload.MigrateObjectsArgs{}},
		{Every: config.ObjectReconcileEvery, Args: upload.ReconcileBucketArgs{}},
		{Every: 24 * time.Hour, Args: assignment.PurgeFilesArgs{}},
		{Every: time.Minute, Args: attendance.FinalizeArgs{}, RunOnStart: true},
		{Every: time.Minute, Args: quiz.SweepArgs{}, RunOnStart: true},
		{Every: 24 * time.Hour, Args: quiz.PurgeEventsArgs{}},
		{Every: 24 * time.Hour, Args: notification.PurgeArgs{}},
		{Every: time.Hour, Args: notification.DigestArgs{}, RunOnStart: true},
		{Every: config.BackupScheduleCheck, Args: backup.ScheduleArgs{}, RunOnStart: true},
		{Every: config.BackupReminderCheck, Args: backup.RemindArgs{}, RunOnStart: true},
		{Every: config.LongJobTimeout, Args: backup.RecoverArgs{}, RunOnStart: true},
	}
}

func (c *Container) RunWorker(ctx context.Context) error {
	listenCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	go c.Settings.Listen(listenCtx)
	if err := c.Notifications.EnsureKeys(ctx); err != nil {
		return err
	}
	workers := river.NewWorkers()
	c.registerWorkers(workers)
	client, err := jobs.NewWorker(c.DB, workers, c.periodicJobs(), c.Logger)
	if err != nil {
		return err
	}
	if err := client.Start(ctx); err != nil {
		return err
	}
	c.Logger.Info("worker started", "version", config.Version)
	<-ctx.Done()
	stopCtx, cancelStop := context.WithTimeout(context.WithoutCancel(ctx), config.ShutdownTimeout)
	defer cancelStop()
	return client.Stop(stopCtx)
}
