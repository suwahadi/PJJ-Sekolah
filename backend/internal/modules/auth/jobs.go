package auth

import (
	"context"

	"github.com/riverqueue/river"
)

type PurgeSessionsArgs struct{}

func (PurgeSessionsArgs) Kind() string { return "auth.purge_sessions" }

type PurgeSessionsWorker struct {
	river.WorkerDefaults[PurgeSessionsArgs]
	Service *Service
}

func (w *PurgeSessionsWorker) Work(ctx context.Context, _ *river.Job[PurgeSessionsArgs]) error {
	_, err := w.Service.PurgeSessions(ctx)
	return err
}
