package app

import (
	"context"
	"time"

	"github.com/riverqueue/river"

	"pjj/internal/modules/attendance"
	"pjj/internal/modules/audit"
	"pjj/internal/modules/auth"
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
	river.AddWorker(workers, &upload.PurgeOrphansWorker{Service: c.Uploads})
	river.AddWorker(workers, &attendance.FinalizeWorker{Service: c.Attendance})
}

func (c *Container) periodicJobs() []jobs.Periodic {
	return []jobs.Periodic{
		{Every: 6 * time.Hour, Args: audit.MaintenanceArgs{}, RunOnStart: true},
		{Every: time.Hour, Args: auth.PurgeSessionsArgs{}},
		{Every: 24 * time.Hour, Args: user.PurgeImportsArgs{}},
		{Every: time.Hour, Args: upload.PurgeOrphansArgs{}},
		{Every: time.Minute, Args: attendance.FinalizeArgs{}, RunOnStart: true},
	}
}

func (c *Container) RunWorker(ctx context.Context) error {
	listenCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	go c.Settings.Listen(listenCtx)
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
