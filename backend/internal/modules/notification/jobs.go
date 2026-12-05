package notification

import (
	"context"

	"github.com/google/uuid"
	"github.com/riverqueue/river"

	"pjj/internal/platform/config"
)

type FanoutArgs struct {
	Topic    string    `json:"topic"`
	EntityID uuid.UUID `json:"entity_id"`
}

func (FanoutArgs) Kind() string { return "notification.fanout" }

type FanoutWorker struct {
	river.WorkerDefaults[FanoutArgs]
	Service *Service
}

func (w *FanoutWorker) Work(ctx context.Context, job *river.Job[FanoutArgs]) error {
	_, err := w.Service.Fanout(ctx, job.Args.Topic, job.Args.EntityID)
	return err
}

type PushArgs struct {
	NotificationID uuid.UUID `json:"notification_id"`
}

func (PushArgs) Kind() string { return "notification.push" }

func (PushArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{Queue: config.QueuePush}
}

type PushWorker struct {
	river.WorkerDefaults[PushArgs]
	Service *Service
}

func (w *PushWorker) Work(ctx context.Context, job *river.Job[PushArgs]) error {
	_, err := w.Service.Push(ctx, job.Args.NotificationID)
	return err
}

type PurgeArgs struct{}

func (PurgeArgs) Kind() string { return "notification.purge" }

type PurgeWorker struct {
	river.WorkerDefaults[PurgeArgs]
	Service *Service
}

func (w *PurgeWorker) Work(ctx context.Context, _ *river.Job[PurgeArgs]) error {
	_, err := w.Service.Purge(ctx)
	return err
}

type DigestArgs struct{}

func (DigestArgs) Kind() string { return "notification.digest" }

type DigestWorker struct {
	river.WorkerDefaults[DigestArgs]
	Service *Service
}

func (w *DigestWorker) Work(ctx context.Context, _ *river.Job[DigestArgs]) error {
	_, err := w.Service.Digest(ctx)
	return err
}
