package quiz_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"pjj/internal/app/apptest"
	"pjj/internal/modules/audit"
	"pjj/internal/modules/questionbank"
	"pjj/internal/modules/quiz"
	"pjj/internal/modules/setting"
	"pjj/internal/platform/access"
	"pjj/internal/platform/database"
	"pjj/internal/platform/fault"
)

type fixture struct {
	env      *apptest.Env
	teacher  access.Actor
	students []access.Actor
	room     apptest.Room
	mcqs     []questionbank.Question
	essay    questionbank.Question
}

func setup(t *testing.T, students int) *fixture {
	t.Helper()
	env := apptest.New(t)
	ctx := context.Background()
	school := env.School(t)
	teacher := school.Teacher(t)
	room := school.Room(t, teacher, students)
	f := &fixture{env: env, teacher: teacher, room: room}
	for _, student := range room.Students {
		student.SessionID = uuid.New()
		f.students = append(f.students, student)
	}
	for i, spec := range []struct {
		difficulty string
		tag        string
	}{{"easy", "aljabar"}, {"easy", "aljabar"}, {"medium", "geometri"}, {"hard", "geometri"}} {
		question, err := env.Questions.Create(ctx, teacher, school.SubjectID, questionbank.Input{
			Type: questionbank.TypeMCQ, Difficulty: spec.difficulty, Body: "Soal pilihan", Weight: 1 + i%2, Tags: []string{spec.tag},
			Options: []questionbank.OptionInput{{Body: "satu", IsCorrect: true}, {Body: "dua"}, {Body: "tiga"}, {Body: "empat"}},
		})
		if err != nil {
			t.Fatal(err)
		}
		f.mcqs = append(f.mcqs, question)
	}
	essay, err := env.Questions.Create(ctx, teacher, school.SubjectID, questionbank.Input{
		Type: questionbank.TypeEssay, Difficulty: "medium", Body: "Jelaskan", Weight: 4, Explanation: "Kunci esai",
	})
	if err != nil {
		t.Fatal(err)
	}
	f.essay = essay
	return f
}

func (f *fixture) quiz(t *testing.T, change func(*quiz.Input)) quiz.Quiz {
	t.Helper()
	now := f.env.Clock.Now()
	in := quiz.Input{
		Title: "Ulangan Harian", OpensAt: now.Add(-time.Minute), ClosesAt: now.Add(2 * time.Hour), DurationMinutes: 30, MaxAttempts: 1,
		ShuffleQuestions: true, ShuffleOptions: true, ShowScore: true, ShowReview: true, SelectionMode: quiz.SelectionManual,
		QuestionIDs: []uuid.UUID{f.mcqs[0].ID, f.mcqs[1].ID, f.essay.ID}, Status: quiz.StatusPublished,
	}
	if change != nil {
		change(&in)
	}
	created, err := f.env.Quizzes.Create(context.Background(), f.teacher, f.room.ID, in)
	if err != nil {
		t.Fatal(err)
	}
	return created
}

func correctOpaque(t *testing.T, item quiz.Item) string {
	t.Helper()
	for opaque, optionID := range item.OptionMap {
		for _, option := range item.Snapshot.Options {
			if option.ID == optionID && option.Correct {
				return opaque
			}
		}
	}
	t.Fatal("no correct option")
	return ""
}

func TestStudentViewNeverLeaksKeys(t *testing.T) {
	f := setup(t, 2)
	ctx := context.Background()
	alice, bob := f.students[0], f.students[1]
	q := f.quiz(t, nil)

	listed, err := f.env.Quizzes.Get(ctx, alice, q.ID)
	if err != nil || len(listed.QuestionIDs) != 0 {
		t.Fatalf("students must not see the question selection: %v %+v", err, listed.QuestionIDs)
	}
	first, err := f.env.Quizzes.Start(ctx, alice, q.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !first.DeadlineAt.Equal(f.env.Clock.Now().Add(30 * time.Minute)) {
		t.Fatalf("deadline must follow the duration, got %v", first.DeadlineAt)
	}
	resumed, err := f.env.Quizzes.Start(ctx, alice, q.ID)
	if err != nil || resumed.ID != first.ID {
		t.Fatalf("starting again must resume the open attempt: %v", err)
	}
	if jobs := f.env.Queue.Take(); len(jobs) != 1 || jobs[0].Kind() != "quiz.auto_submit" {
		t.Fatalf("auto submit must be scheduled once, got %v", jobs)
	}
	view, err := f.env.Quizzes.View(ctx, alice, first.ID)
	if err != nil {
		t.Fatal(err)
	}
	if view.ShowKeys || view.ShowScore || len(view.Items) != 3 {
		t.Fatalf("open attempt must hide keys and score: %+v", view)
	}
	other, err := f.env.Quizzes.Start(ctx, bob, q.ID)
	if err != nil {
		t.Fatal(err)
	}
	otherView, err := f.env.Quizzes.View(ctx, bob, other.ID)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, item := range view.Items {
		for opaque, optionID := range item.OptionMap {
			seen[opaque] = true
			if opaque == optionID.String() {
				t.Fatal("option IDs sent to students must be opaque")
			}
		}
	}
	for _, item := range otherView.Items {
		for opaque := range item.OptionMap {
			if seen[opaque] {
				t.Fatal("opaque option IDs must be unique per attempt")
			}
		}
	}
	if _, err := f.env.Quizzes.View(ctx, bob, first.ID); !fault.HasCode(err, fault.ErrNotFound.Code) {
		t.Fatalf("students cannot open another student's attempt, got %v", err)
	}
	staff, err := f.env.Quizzes.View(ctx, f.teacher, first.ID)
	if err != nil || !staff.ShowKeys {
		t.Fatalf("teachers see keys: %v", err)
	}

	var mcqItem, essayItem quiz.Item
	for _, item := range view.Items {
		if item.QuestionID == f.essay.ID {
			essayItem = item
		} else if mcqItem.ID == uuid.Nil {
			mcqItem = item
		}
	}
	correct := correctOpaque(t, mcqItem)
	wrong := "tidak-ada"
	if _, _, err := f.env.Quizzes.Answer(ctx, alice, first.ID, mcqItem.ID, quiz.AnswerInput{OptionID: &wrong, Revision: 1, IdempotencyKey: "k1"}); !fault.HasCode(err, fault.CodeValidation) {
		t.Fatalf("unknown opaque options must be rejected, got %v", err)
	}
	if _, _, err := f.env.Quizzes.Answer(ctx, alice, first.ID, mcqItem.ID, quiz.AnswerInput{OptionID: &correct, Revision: 2, IdempotencyKey: "k2"}); err != nil {
		t.Fatal(err)
	}
	var stale string
	for opaque := range mcqItem.OptionMap {
		if opaque != correct {
			stale = opaque
			break
		}
	}
	kept, _, err := f.env.Quizzes.Answer(ctx, alice, first.ID, mcqItem.ID, quiz.AnswerInput{OptionID: &stale, Revision: 1, IdempotencyKey: "k3"})
	if err != nil || kept.Revision != 2 || *kept.OptionID != mcqItem.OptionMap[correct] {
		t.Fatalf("an older revision must not overwrite a newer answer: %v %+v", err, kept)
	}
	text := "Fotosintesis adalah proses"
	if _, _, err := f.env.Quizzes.Answer(ctx, alice, first.ID, essayItem.ID, quiz.AnswerInput{EssayText: &text, Revision: 1, IdempotencyKey: "k4"}); err != nil {
		t.Fatal(err)
	}

	submitted, err := f.env.Quizzes.Submit(ctx, alice, first.ID)
	if err != nil {
		t.Fatal(err)
	}
	if submitted.Status != quiz.AttemptSubmitted || !submitted.NeedsReview || submitted.Score == nil {
		t.Fatalf("unexpected submitted attempt %+v", submitted)
	}
	again, err := f.env.Quizzes.Submit(ctx, alice, first.ID)
	if err != nil || again.ID != first.ID {
		t.Fatalf("submitting twice must be idempotent: %v", err)
	}
	if _, _, err := f.env.Quizzes.Timeline(ctx, alice, first.ID); err == nil {
		t.Fatal("students cannot read the exam timeline")
	}
	_, timeline, err := f.env.Quizzes.Timeline(ctx, f.teacher, first.ID)
	if err != nil {
		t.Fatal(err)
	}
	var kinds []string
	for _, entry := range timeline {
		kinds = append(kinds, entry.Type)
	}
	if strings.Join(kinds, ",") != "started,answer_saved,answer_saved,submitted" {
		t.Fatalf("timeline must list the start, each accepted answer and the submission: %v", kinds)
	}
	if _, _, err := f.env.Quizzes.Answer(ctx, alice, first.ID, mcqItem.ID, quiz.AnswerInput{OptionID: &correct, Revision: 3, IdempotencyKey: "k5"}); !fault.HasCode(err, "quiz.attempt_closed") {
		t.Fatalf("answers after submission must be rejected, got %v", err)
	}
	afterSubmit, err := f.env.Quizzes.View(ctx, alice, first.ID)
	if err != nil || !afterSubmit.ShowScore || afterSubmit.ShowKeys {
		t.Fatalf("review must wait until the quiz closes: %v %+v", err, afterSubmit)
	}
	f.env.Clock.Advance(3 * time.Hour)
	closed, err := f.env.Quizzes.View(ctx, alice, first.ID)
	if err != nil || !closed.ShowKeys {
		t.Fatalf("review opens after the quiz closes: %v", err)
	}
	if _, err := f.env.Quizzes.Start(ctx, alice, q.ID); !fault.HasCode(err, "quiz.not_open") {
		t.Fatalf("closed quizzes cannot be started, got %v", err)
	}
}

func TestViolationsLockAndProctorControls(t *testing.T) {
	f := setup(t, 1)
	ctx := context.Background()
	alice := f.students[0]
	f.env.SetSetting(t, setting.GroupExam, setting.KeyTimerRunsWhenLocked, false)
	limit := 2
	q := f.quiz(t, func(in *quiz.Input) { in.AntiCheat.ViolationLimit = &limit })
	attempt, err := f.env.Quizzes.Start(ctx, alice, q.ID)
	if err != nil {
		t.Fatal(err)
	}

	result, err := f.env.Quizzes.Event(ctx, alice, attempt.ID, quiz.EventInput{Type: quiz.EventCopy})
	if err != nil || result.Counted {
		t.Fatalf("copy events are recorded but not counted: %v %+v", err, result)
	}
	if _, err := f.env.Quizzes.Event(ctx, alice, attempt.ID, quiz.EventInput{Type: "teleport"}); !fault.HasCode(err, fault.CodeValidation) {
		t.Fatalf("unknown events must be rejected, got %v", err)
	}
	result, err = f.env.Quizzes.Event(ctx, alice, attempt.ID, quiz.EventInput{Type: quiz.EventVisibilityHidden})
	if err != nil || !result.Counted || result.Attempt.Strikes != 1 {
		t.Fatalf("first violation must count: %v %+v", err, result)
	}
	result, err = f.env.Quizzes.Event(ctx, alice, attempt.ID, quiz.EventInput{Type: quiz.EventBlur})
	if err != nil || result.Counted {
		t.Fatalf("events within the debounce window must not count: %v %+v", err, result)
	}
	f.env.Clock.Advance(5 * time.Second)
	result, err = f.env.Quizzes.Event(ctx, alice, attempt.ID, quiz.EventInput{Type: quiz.EventPageHide})
	if err != nil || result.Attempt.Status != quiz.AttemptLocked {
		t.Fatalf("reaching the limit must lock the attempt: %v %+v", err, result)
	}
	view, _ := f.env.Quizzes.View(ctx, alice, attempt.ID)
	itemID := view.Items[0].ID
	if _, _, err := f.env.Quizzes.Answer(ctx, alice, attempt.ID, itemID, quiz.AnswerInput{Revision: 1, IdempotencyKey: "a"}); !fault.HasCode(err, "quiz.attempt_locked") {
		t.Fatalf("locked attempts reject answers, got %v", err)
	}

	f.env.Clock.Advance(10 * time.Minute)
	if _, err := f.env.Quizzes.Unlock(ctx, f.teacher, attempt.ID, "  ", 0); !fault.HasCode(err, fault.CodeValidation) {
		t.Fatalf("unlock requires a reason, got %v", err)
	}
	if _, err := f.env.Quizzes.Unlock(ctx, alice, attempt.ID, "saya sendiri", 0); err == nil {
		t.Fatal("students cannot unlock")
	}
	unlocked, err := f.env.Quizzes.Unlock(ctx, f.teacher, attempt.ID, "Sinyal hilang", 5)
	if err != nil {
		t.Fatal(err)
	}
	if unlocked.Status != quiz.AttemptInProgress || unlocked.Strikes != 0 || unlocked.ViolationCount != 2 {
		t.Fatalf("unlock must reset strikes and keep the total: %+v", unlocked)
	}
	if want := attempt.DeadlineAt.Add(15 * time.Minute); !unlocked.DeadlineAt.Equal(want) {
		t.Fatalf("locked time and extra minutes must be added back: got %v want %v", unlocked.DeadlineAt, want)
	}
	phone := alice
	phone.SessionID = uuid.New()
	if _, err := f.env.Quizzes.Start(ctx, phone, q.ID); err != nil {
		t.Fatalf("unlock releases the device binding: %v", err)
	}
	if _, err := f.env.Quizzes.View(ctx, alice, attempt.ID); !fault.HasCode(err, "quiz.attempt_other_device") {
		t.Fatalf("the old device must now be rejected, got %v", err)
	}
	extended, err := f.env.Quizzes.Extend(ctx, f.teacher, attempt.ID, "Kendala listrik", 10)
	if err != nil || !extended.DeadlineAt.Equal(unlocked.DeadlineAt.Add(10*time.Minute)) {
		t.Fatalf("extend failed: %v %+v", err, extended)
	}
	events, err := f.env.Quizzes.Events(ctx, f.teacher, attempt.ID)
	if err != nil {
		t.Fatal(err)
	}
	types := map[string]int{}
	for _, event := range events {
		types[event.Type]++
	}
	if types[quiz.EventSessionConflict] != 1 || types[quiz.EventUnlocked] != 1 || types[quiz.EventExtended] != 1 || types[quiz.EventCopy] != 1 {
		t.Fatalf("unexpected event log %v", types)
	}
	reset, err := f.env.Quizzes.Reset(ctx, f.teacher, attempt.ID, "Ulang dari awal")
	if err != nil || reset.Status != quiz.AttemptVoid {
		t.Fatalf("reset failed: %v %+v", err, reset)
	}
	if retry, err := f.env.Quizzes.Start(ctx, phone, q.ID); err != nil || retry.AttemptNo != 2 {
		t.Fatalf("void attempts do not use up attempts: %v %+v", err, retry)
	}
	entity := "quiz_attempt"
	logs, err := f.env.Audit.List(ctx, audit.Filter{Entity: &entity}, database.Page{Limit: 10})
	if err != nil || len(logs) != 3 {
		t.Fatalf("unlock, extend and reset must be audited: %v %d", err, len(logs))
	}
}

func TestAutoSubmitEssayGradingAndAnalysis(t *testing.T) {
	f := setup(t, 3)
	ctx := context.Background()
	q := f.quiz(t, func(in *quiz.Input) { in.ShuffleQuestions, in.ShuffleOptions = false, false })
	var attempts []quiz.Attempt
	for i, student := range f.students {
		attempt, err := f.env.Quizzes.Start(ctx, student, q.ID)
		if err != nil {
			t.Fatal(err)
		}
		attempts = append(attempts, attempt)
		view, err := f.env.Quizzes.View(ctx, student, attempt.ID)
		if err != nil {
			t.Fatal(err)
		}
		for _, item := range view.Items {
			if item.QuestionID == f.essay.ID {
				text := "Jawaban esai"
				if _, _, err := f.env.Quizzes.Answer(ctx, student, attempt.ID, item.ID, quiz.AnswerInput{EssayText: &text, Revision: 1, IdempotencyKey: "e"}); err != nil {
					t.Fatal(err)
				}
				continue
			}
			pick := item.Snapshot.Options[i%2].ID
			for opaque, optionID := range item.OptionMap {
				if optionID == pick {
					if _, _, err := f.env.Quizzes.Answer(ctx, student, attempt.ID, item.ID, quiz.AnswerInput{OptionID: &opaque, Revision: 1, IdempotencyKey: "m"}); err != nil {
						t.Fatal(err)
					}
				}
			}
		}
	}
	if wait, err := f.env.Quizzes.AutoSubmit(ctx, attempts[0].ID); err != nil || wait <= 0 {
		t.Fatal(wait, err)
	}
	if still, _ := f.env.Quizzes.View(ctx, f.teacher, attempts[0].ID); still.Attempt.Status != quiz.AttemptInProgress {
		t.Fatal("auto submit before the deadline must only reschedule")
	}
	f.env.Clock.Advance(31 * time.Minute)
	view, _ := f.env.Quizzes.View(ctx, f.students[0], attempts[0].ID)
	if _, _, err := f.env.Quizzes.Answer(ctx, f.students[0], attempts[0].ID, view.Items[0].ID, quiz.AnswerInput{Revision: 5, IdempotencyKey: "late"}); !fault.HasCode(err, "quiz.time_up") {
		t.Fatalf("answers after deadline and grace must be rejected, got %v", err)
	}
	swept, err := f.env.Quizzes.SweepOverdue(ctx)
	if err != nil || swept != 3 {
		t.Fatalf("sweep must submit every overdue attempt: %v %d", err, swept)
	}
	listed, err := f.env.Quizzes.Attempts(ctx, f.teacher, q.ID)
	if err != nil || len(listed) != 3 {
		t.Fatalf("unexpected attempts %v %d", err, len(listed))
	}
	for _, attempt := range listed {
		if attempt.Status != quiz.AttemptSubmitted || attempt.SubmitReason == nil || *attempt.SubmitReason != quiz.ReasonTimeout || !attempt.NeedsReview {
			t.Fatalf("unexpected swept attempt %+v", attempt)
		}
		if attempt.ItemCount != 3 || attempt.AnsweredCount != 3 {
			t.Fatalf("progress counts wrong: %+v", attempt)
		}
	}

	essays, err := f.env.Quizzes.Essays(ctx, f.teacher, q.ID)
	if err != nil || len(essays) != 3 {
		t.Fatalf("expected 3 ungraded essays: %v %d", err, len(essays))
	}
	if _, err := f.env.Quizzes.GradeEssay(ctx, f.teacher, essays[0].Answer.ID, 9); !fault.HasCode(err, fault.CodeValidation) {
		t.Fatalf("essay points above the weight must be rejected, got %v", err)
	}
	graded, err := f.env.Quizzes.GradeEssay(ctx, f.teacher, essays[0].Answer.ID, 4)
	if err != nil || graded.NeedsReview || graded.Score == nil {
		t.Fatalf("grading must recompute the score: %v %+v", err, graded)
	}
	if remaining, _ := f.env.Quizzes.Essays(ctx, f.teacher, q.ID); len(remaining) != 2 {
		t.Fatalf("graded essays must leave the queue, %d left", len(remaining))
	}
	if logs, _ := f.env.Audit.List(ctx, audit.Filter{Entity: ptr("attempt_answer")}, database.Page{Limit: 5}); len(logs) != 1 {
		t.Fatalf("essay grading must be audited, got %d", len(logs))
	}

	stats, err := f.env.Quizzes.Analysis(ctx, f.teacher, q.ID)
	if err != nil || len(stats) != 3 {
		t.Fatalf("analysis failed: %v %d", err, len(stats))
	}
	for _, stat := range stats {
		if stat.Type != questionbank.TypeMCQ {
			continue
		}
		if stat.Responses != 3 || stat.CorrectPercent == nil || *stat.CorrectPercent < 66 || *stat.CorrectPercent > 67 {
			t.Fatalf("unexpected item statistics %+v", stat)
		}
		if stat.Options[0].Count != 2 || stat.Options[1].Count != 1 || !stat.Options[0].Correct {
			t.Fatalf("unexpected option counts %+v", stat.Options)
		}
	}
	if _, err := f.env.Quizzes.Analysis(ctx, f.students[0], q.ID); err == nil {
		t.Fatal("students cannot see the analysis")
	}
}

func TestPackageSelectionAndLimits(t *testing.T) {
	f := setup(t, 2)
	ctx := context.Background()
	now := f.env.Clock.Now()
	base := quiz.Input{
		Title: "Paket", OpensAt: now, ClosesAt: now.Add(10 * time.Minute), DurationMinutes: 60, MaxAttempts: 2,
		SelectionMode: quiz.SelectionPackage, Status: quiz.StatusPublished,
	}
	tooMany := base
	tooMany.PackageRules = []quiz.PackageRule{{Difficulty: "easy", Count: 3}}
	if _, err := f.env.Quizzes.Create(ctx, f.teacher, f.room.ID, tooMany); !fault.HasCode(err, fault.CodeValidation) {
		t.Fatalf("rules larger than the pool must be rejected, got %v", err)
	}
	invalid := base
	invalid.OpensAt = base.ClosesAt
	if _, err := f.env.Quizzes.Create(ctx, f.teacher, f.room.ID, invalid); !fault.HasCode(err, fault.CodeValidation) {
		t.Fatalf("an empty window must be rejected, got %v", err)
	}
	base.PackageRules = []quiz.PackageRule{{Difficulty: "easy", Count: 1}, {Difficulty: "medium", Tags: []string{"Geometri"}, Count: 1}, {Difficulty: "hard", Count: 1}}
	q, err := f.env.Quizzes.Create(ctx, f.teacher, f.room.ID, base)
	if err != nil {
		t.Fatal(err)
	}
	alice := f.students[0]
	first, err := f.env.Quizzes.Start(ctx, alice, q.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !first.DeadlineAt.Equal(q.ClosesAt) {
		t.Fatalf("deadline must not pass the close time, got %v", first.DeadlineAt)
	}
	view, err := f.env.Quizzes.View(ctx, alice, first.ID)
	if err != nil || len(view.Items) != 3 {
		t.Fatalf("package must draw 3 questions: %v %d", err, len(view.Items))
	}
	easy, geometry := 0, 0
	for _, item := range view.Items {
		switch item.QuestionID {
		case f.mcqs[0].ID, f.mcqs[1].ID:
			easy++
		case f.mcqs[2].ID, f.mcqs[3].ID:
			geometry++
		}
	}
	if easy != 1 || geometry != 2 {
		t.Fatalf("rules not honored: easy=%d geometry=%d", easy, geometry)
	}
	base.PackageRules = []quiz.PackageRule{{Difficulty: "easy", Count: 2}}
	if _, err := f.env.Quizzes.Update(ctx, f.teacher, q.ID, base); !fault.HasCode(err, "quiz.has_attempts") {
		t.Fatalf("selection cannot change after attempts start, got %v", err)
	}
	if err := f.env.Quizzes.Delete(ctx, f.teacher, q.ID); !fault.HasCode(err, "quiz.has_attempts") {
		t.Fatalf("quizzes with attempts cannot be deleted, got %v", err)
	}
	if _, err := f.env.Quizzes.Submit(ctx, alice, first.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := f.env.Quizzes.Start(ctx, alice, q.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := f.env.Quizzes.Submit(ctx, alice, first.ID); err != nil {
		t.Fatal(err)
	}
	second, _ := f.env.Quizzes.Start(ctx, alice, q.ID)
	if _, err := f.env.Quizzes.Submit(ctx, alice, second.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := f.env.Quizzes.Start(ctx, alice, q.ID); !fault.HasCode(err, "quiz.no_attempts_left") {
		t.Fatalf("max attempts must be enforced, got %v", err)
	}
	draft := base
	draft.Status = quiz.StatusDraft
	hidden, err := f.env.Quizzes.Create(ctx, f.teacher, f.room.ID, draft)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.env.Quizzes.Start(ctx, f.students[1], hidden.ID); err == nil {
		t.Fatal("draft quizzes cannot be started")
	}
}

func ptr[T any](value T) *T {
	return &value
}
