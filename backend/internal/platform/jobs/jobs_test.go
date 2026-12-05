package jobs_test

import (
	"context"
	"testing"
	"time"

	"github.com/riverqueue/river"

	"pjj/internal/modules/attendance"
	"pjj/internal/modules/notification"
	"pjj/internal/modules/quiz"
	"pjj/internal/platform/config"
	"pjj/internal/platform/jobs"
	"pjj/internal/platform/testkit"
)

type queuedArgs interface {
	river.JobArgs
	InsertOpts() river.InsertOpts
}

func TestTimeCriticalJobsUseDedicatedQueues(t *testing.T) {
	cases := map[queuedArgs]string{
		quiz.AutoSubmitArgs{}:     config.QueueCritical,
		quiz.SweepArgs{}:          config.QueueCritical,
		attendance.FinalizeArgs{}: config.QueueCritical,
		notification.PushArgs{}:   config.QueuePush,
	}
	for args, queue := range cases {
		if got := args.InsertOpts().Queue; got != queue {
			t.Errorf("%s queue = %q, want %q", args.Kind(), got, queue)
		}
	}
}

type noopArgs struct{}

func (noopArgs) Kind() string { return "test.noop" }

type noopWorker struct {
	river.WorkerDefaults[noopArgs]
}

func (noopWorker) Work(context.Context, *river.Job[noopArgs]) error { return nil }

func TestWorkerClientAcceptsQueueConfig(t *testing.T) {
	workers := river.NewWorkers()
	river.AddWorker(workers, &noopWorker{})
	periodic := []jobs.Periodic{{Every: time.Hour, Args: noopArgs{}}}
	if _, err := jobs.NewWorker(testkit.DB(t), workers, periodic, testkit.Logger()); err != nil {
		t.Fatal(err)
	}
}
