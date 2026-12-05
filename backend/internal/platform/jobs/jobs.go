package jobs

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"

	"pjj/internal/platform/config"
	"pjj/internal/platform/database"
)

type Enqueuer interface {
	Enqueue(ctx context.Context, args river.JobArgs, opts *river.InsertOpts) error
	EnqueueMany(ctx context.Context, args []river.JobArgs) error
}

type Client struct {
	river *river.Client[pgx.Tx]
}

func NewInserter(db *database.DB, logger *slog.Logger) (*Client, error) {
	client, err := river.NewClient(riverpgxv5.New(db.Pool()), &river.Config{Logger: logger, Schema: config.JobSchema})
	if err != nil {
		return nil, fmt.Errorf("river inserter: %w", err)
	}
	return &Client{river: client}, nil
}

type Periodic struct {
	Every      time.Duration
	Args       river.JobArgs
	RunOnStart bool
}

func NewWorker(db *database.DB, workers *river.Workers, periodic []Periodic, logger *slog.Logger) (*Client, error) {
	periodicJobs := make([]*river.PeriodicJob, len(periodic))
	for i, job := range periodic {
		args := job.Args
		periodicJobs[i] = river.NewPeriodicJob(
			river.PeriodicInterval(job.Every),
			func() (river.JobArgs, *river.InsertOpts) { return args, nil },
			&river.PeriodicJobOpts{RunOnStart: job.RunOnStart},
		)
	}
	client, err := river.NewClient(riverpgxv5.New(db.Pool()), &river.Config{
		Logger:               logger,
		Schema:               config.JobSchema,
		Workers:              workers,
		PeriodicJobs:         periodicJobs,
		MaxAttempts:          config.JobMaxAttempts,
		RescueStuckJobsAfter: config.BackupJobTimeout + time.Hour,
		Queues: map[string]river.QueueConfig{
			river.QueueDefault:   {MaxWorkers: config.WorkerConcurrency},
			config.QueueCritical: {MaxWorkers: config.CriticalConcurrency},
			config.QueuePush:     {MaxWorkers: config.PushConcurrency},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("river worker: %w", err)
	}
	return &Client{river: client}, nil
}

func (c *Client) Enqueue(ctx context.Context, args river.JobArgs, opts *river.InsertOpts) error {
	if tx, ok := database.TxFrom(ctx); ok {
		_, err := c.river.InsertTx(ctx, tx, args, opts)
		return err
	}
	_, err := c.river.Insert(ctx, args, opts)
	return err
}

func (c *Client) EnqueueMany(ctx context.Context, args []river.JobArgs) error {
	if len(args) == 0 {
		return nil
	}
	params := make([]river.InsertManyParams, len(args))
	for i, a := range args {
		params[i] = river.InsertManyParams{Args: a}
	}
	if tx, ok := database.TxFrom(ctx); ok {
		_, err := c.river.InsertManyTx(ctx, tx, params)
		return err
	}
	_, err := c.river.InsertMany(ctx, params)
	return err
}

func (c *Client) Start(ctx context.Context) error {
	return c.river.Start(ctx)
}

func (c *Client) Stop(ctx context.Context) error {
	return c.river.Stop(ctx)
}

func Unique(by time.Duration) *river.InsertOpts {
	return &river.InsertOpts{UniqueOpts: river.UniqueOpts{ByArgs: true, ByPeriod: by}}
}

func At(when time.Time) *river.InsertOpts {
	return &river.InsertOpts{ScheduledAt: when}
}
