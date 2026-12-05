package quiz_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"

	"pjj/internal/modules/quiz"
	"pjj/internal/modules/setting"
	"pjj/internal/modules/upload"
	"pjj/internal/platform/access"
	"pjj/internal/platform/fault"
)

func (f *fixture) mcqQuiz(t *testing.T, change func(*quiz.Input)) quiz.Quiz {
	t.Helper()
	return f.quiz(t, func(in *quiz.Input) {
		in.QuestionIDs = []uuid.UUID{f.mcqs[0].ID, f.mcqs[1].ID}
		if change != nil {
			change(in)
		}
	})
}

func listed(t *testing.T, f *fixture, actor access.Actor, id uuid.UUID) quiz.Quiz {
	t.Helper()
	items, err := f.env.Quizzes.List(context.Background(), actor, f.room.ID)
	if err != nil {
		t.Fatal(err)
	}
	for _, item := range items {
		if item.ID == id {
			return item
		}
	}
	t.Fatalf("quiz %s missing from list", id)
	return quiz.Quiz{}
}

func TestHiddenScoresAndOpenAttempt(t *testing.T) {
	f := setup(t, 1)
	ctx := context.Background()
	alice := f.students[0]
	hidden := f.mcqQuiz(t, func(in *quiz.Input) { in.ShowScore = false })
	shown := f.mcqQuiz(t, nil)

	attempt, err := f.env.Quizzes.Start(ctx, alice, hidden.ID)
	if err != nil {
		t.Fatal(err)
	}
	if item := listed(t, f, alice, hidden.ID); item.OpenAttemptID == nil || *item.OpenAttemptID != attempt.ID {
		t.Fatalf("the list must point to the open attempt: %+v", item.OpenAttemptID)
	}
	got, err := f.env.Quizzes.Get(ctx, alice, hidden.ID)
	if err != nil || got.OpenAttemptID == nil || *got.OpenAttemptID != attempt.ID || len(got.QuestionIDs) != 0 {
		t.Fatalf("get must point to the open attempt and hide questions: %v %+v", err, got)
	}
	if _, err := f.env.Quizzes.Submit(ctx, alice, attempt.ID); err != nil {
		t.Fatal(err)
	}
	item := listed(t, f, alice, hidden.ID)
	if item.OpenAttemptID != nil || item.MyBestScore != nil || item.MyAttemptCount != 1 {
		t.Fatalf("hidden scores must not leak through the list: %+v", item)
	}

	other, err := f.env.Quizzes.Start(ctx, alice, shown.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.env.Quizzes.Submit(ctx, alice, other.ID); err != nil {
		t.Fatal(err)
	}
	if item := listed(t, f, alice, shown.ID); item.MyBestScore == nil {
		t.Fatal("quizzes that show scores still report the best score")
	}

	staff, err := f.env.Grading.Recap(ctx, f.teacher, f.room.ID)
	if err != nil || len(staff.Students) != 1 || staff.Students[0].QuizCount != 2 {
		t.Fatalf("teachers see every submitted quiz: %v %+v", err, staff.Students)
	}
	own, err := f.env.Grading.Recap(ctx, alice, f.room.ID)
	if err != nil || len(own.Students) != 1 || own.Students[0].QuizCount != 1 {
		t.Fatalf("students must not see hidden scores of open quizzes: %v %+v", err, own.Students)
	}
	f.env.Clock.Advance(2*time.Hour + time.Minute)
	own, err = f.env.Grading.Recap(ctx, alice, f.room.ID)
	if err != nil || own.Students[0].QuizCount != 2 {
		t.Fatalf("hidden scores count once the quiz has closed: %v %+v", err, own.Students)
	}

	stranger := upload.File{ID: uuid.New()}
	if allowed, err := f.env.Quizzes.AttemptFileAccess(ctx, alice, stranger); err != nil || allowed {
		t.Fatalf("unknown files are not attempt files: %v %v", allowed, err)
	}
	if allowed, err := f.env.Questions.StaffFileAccess(ctx, alice, stranger); err != nil || allowed {
		t.Fatalf("students never get staff file access: %v %v", allowed, err)
	}
}

func TestReviewWaitsForEveryLiveAttempt(t *testing.T) {
	f := setup(t, 3)
	ctx := context.Background()
	alice, bob, carol := f.students[0], f.students[1], f.students[2]
	q := f.mcqQuiz(t, nil)

	first, err := f.env.Quizzes.Start(ctx, alice, q.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.env.Quizzes.Submit(ctx, alice, first.ID); err != nil {
		t.Fatal(err)
	}
	late, err := f.env.Quizzes.Start(ctx, bob, q.ID)
	if err != nil {
		t.Fatal(err)
	}
	idle, err := f.env.Quizzes.Start(ctx, carol, q.ID)
	if err != nil {
		t.Fatal(err)
	}
	f.env.Clock.Advance(10 * time.Minute)
	if _, err := f.env.Quizzes.Extend(ctx, f.teacher, late.ID, "Kendala jaringan", 120); err != nil {
		t.Fatal(err)
	}

	f.env.Clock.Advance(2 * time.Hour)
	view, err := f.env.Quizzes.View(ctx, alice, first.ID)
	if err != nil || view.ShowReview || view.ShowKeys {
		t.Fatalf("review must wait while another attempt can still answer: %v %+v", err, view.ShowReview)
	}
	if _, err := f.env.Quizzes.Extend(ctx, f.teacher, idle.ID, "Terlambat", 30); !fault.HasCode(err, "quiz.time_up") {
		t.Fatalf("expired attempts cannot be extended, got %v", err)
	}
	if _, err := f.env.Quizzes.Submit(ctx, bob, late.ID); err != nil {
		t.Fatal(err)
	}
	view, err = f.env.Quizzes.View(ctx, alice, first.ID)
	if err != nil || !view.ShowReview {
		t.Fatalf("review opens once no attempt can answer: %v %+v", err, view.ShowReview)
	}
}

func TestPausedLockedAttemptWaitsForClose(t *testing.T) {
	f := setup(t, 1)
	ctx := context.Background()
	alice := f.students[0]
	f.env.SetSetting(t, setting.GroupExam, setting.KeyTimerRunsWhenLocked, false)
	limit := 2
	q := f.mcqQuiz(t, func(in *quiz.Input) { in.AntiCheat.ViolationLimit = &limit })
	attempt, err := f.env.Quizzes.Start(ctx, alice, q.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.env.Quizzes.Event(ctx, alice, attempt.ID, quiz.EventInput{Type: quiz.EventVisibilityHidden}); err != nil {
		t.Fatal(err)
	}
	f.env.Clock.Advance(5 * time.Second)
	result, err := f.env.Quizzes.Event(ctx, alice, attempt.ID, quiz.EventInput{Type: quiz.EventPageHide})
	if err != nil || result.Attempt.Status != quiz.AttemptLocked {
		t.Fatalf("expected a locked attempt: %v %+v", err, result)
	}

	f.env.Clock.Advance(31 * time.Minute)
	if wait, err := f.env.Quizzes.AutoSubmit(ctx, attempt.ID); err != nil || wait <= 0 {
		t.Fatalf("a paused locked attempt must be rescheduled: %v %v", wait, err)
	}
	if swept, err := f.env.Quizzes.SweepOverdue(ctx); err != nil || swept != 0 {
		t.Fatalf("the sweep must skip paused locked attempts: %v %v", swept, err)
	}
	if view, _ := f.env.Quizzes.View(ctx, f.teacher, attempt.ID); view.Attempt.Status != quiz.AttemptLocked {
		t.Fatalf("the attempt must stay locked, got %v", view.Attempt.Status)
	}

	f.env.Clock.Advance(90 * time.Minute)
	if swept, err := f.env.Quizzes.SweepOverdue(ctx); err != nil || swept != 1 {
		t.Fatalf("the sweep submits paused attempts after the quiz closes: %v %v", swept, err)
	}
	if view, _ := f.env.Quizzes.View(ctx, f.teacher, attempt.ID); view.Attempt.Status != quiz.AttemptSubmitted {
		t.Fatalf("expected a submitted attempt, got %v", view.Attempt.Status)
	}
}

func TestUnlockReschedulesAutoSubmit(t *testing.T) {
	f := setup(t, 1)
	ctx := context.Background()
	alice := f.students[0]
	f.env.SetSetting(t, setting.GroupExam, setting.KeyTimerRunsWhenLocked, false)
	limit := 2
	q := f.mcqQuiz(t, func(in *quiz.Input) { in.AntiCheat.ViolationLimit = &limit })
	attempt, err := f.env.Quizzes.Start(ctx, alice, q.ID)
	if err != nil {
		t.Fatal(err)
	}
	for _, event := range []string{quiz.EventVisibilityHidden, quiz.EventPageHide} {
		if _, err := f.env.Quizzes.Event(ctx, alice, attempt.ID, quiz.EventInput{Type: event}); err != nil {
			t.Fatal(err)
		}
		f.env.Clock.Advance(5 * time.Second)
	}
	f.env.Clock.Advance(40 * time.Minute)
	f.env.Queue.Take()
	unlocked, err := f.env.Quizzes.Unlock(ctx, f.teacher, attempt.ID, "Sinyal hilang", 0)
	if err != nil {
		t.Fatal(err)
	}
	grace := 30 * time.Second
	found := false
	for _, job := range f.env.Queue.TakeScheduled() {
		if job.Args.Kind() == "quiz.auto_submit" && job.At != nil && job.At.Equal(unlocked.DeadlineAt.Add(grace)) {
			found = true
		}
	}
	if !found || !unlocked.DeadlineAt.After(f.env.Clock.Now()) {
		t.Fatalf("unlock must move the deadline and reschedule the auto submit: %v %v", unlocked.DeadlineAt, found)
	}
}
