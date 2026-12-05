package notification_test

import (
	"context"
	"errors"
	"testing"

	"pjj/internal/app/apptest"
	"pjj/internal/modules/announcement"
	"pjj/internal/modules/notification"
)

func pushCount(env *apptest.Env) int {
	count := 0
	for _, job := range env.Queue.Take() {
		if _, ok := job.(notification.PushArgs); ok {
			count++
		}
	}
	return count
}

func TestFanoutRetryRequeuesPushesAfterEnqueueFailure(t *testing.T) {
	env := apptest.New(t)
	ctx := context.Background()
	school := env.School(t)
	teacher := school.Teacher(t)
	school.Teacher(t)
	env.Queue.Take()

	if _, err := env.Announcements.Create(ctx, env.Admin, announcement.Input{Title: "Rapat", Body: "Jumat.", Audience: announcement.AudienceTeachers}); err != nil {
		t.Fatal(err)
	}
	jobs := fanouts(t, env)
	if len(jobs) != 1 {
		t.Fatalf("expected one fan-out job, got %d", len(jobs))
	}
	args := jobs[0].Args.(notification.FanoutArgs)

	env.Queue.ManyErr = errors.New("queue unavailable")
	if _, err := env.Notifications.Fanout(ctx, args.Topic, args.EntityID); err == nil {
		t.Fatal("a failed push enqueue must fail the fan-out so it is retried")
	}
	if len(inbox(t, env, teacher)) != 0 {
		t.Fatal("notifications must roll back with the failed push enqueue")
	}

	env.Queue.ManyErr = nil
	created, err := env.Notifications.Fanout(ctx, args.Topic, args.EntityID)
	if err != nil || created != 2 {
		t.Fatalf("the retry must create every notification, got %d %v", created, err)
	}
	if got := pushCount(env); got != 2 {
		t.Fatalf("the retry must queue a push per notification, got %d", got)
	}
	if created, err := env.Notifications.Fanout(ctx, args.Topic, args.EntityID); err != nil || created != 0 || pushCount(env) != 0 {
		t.Fatalf("a duplicate run must not notify or push twice, got %d %v", created, err)
	}
}
