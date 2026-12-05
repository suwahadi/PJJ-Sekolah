package assignment_test

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"pjj/internal/app/apptest"
	"pjj/internal/modules/assignment"
	"pjj/internal/platform/fault"
)

func TestConcurrentSubmissionsAreSerialized(t *testing.T) {
	env := apptest.New(t)
	ctx := context.Background()
	school := env.School(t)
	teacher := school.Teacher(t)
	room := school.Room(t, teacher, 1)
	alice := room.Students[0]
	task, err := env.Assignments.Create(ctx, teacher, room.ID, assignment.Input{
		Title: "Esai", DueAt: env.Clock.Now().Add(time.Hour), MaxScore: 100, SubmissionType: assignment.TypeText, Status: assignment.StatusPublished,
	})
	if err != nil {
		t.Fatal(err)
	}

	const workers = 6
	ids := make([]uuid.UUID, workers)
	errs := make([]error, workers)
	var wg sync.WaitGroup
	for i := range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			created, err := env.Assignments.Submit(ctx, alice, task.ID, assignment.SubmitInput{IdempotencyKey: "same", Text: "Jawaban"})
			ids[i], errs[i] = created.ID, err
		}()
	}
	wg.Wait()
	for i := range workers {
		if errs[i] != nil || ids[i] != ids[0] {
			t.Fatalf("concurrent replays must return one submission: %v %v %v", errs[i], ids[i], ids[0])
		}
	}

	versions := make([]int, workers)
	for i := range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			created, err := env.Assignments.Submit(ctx, alice, task.ID, assignment.SubmitInput{IdempotencyKey: fmt.Sprintf("k%d", i), Text: "Revisi"})
			versions[i], errs[i] = created.Version, err
		}()
	}
	wg.Wait()
	seen := map[int]bool{}
	for i := range workers {
		if errs[i] != nil || seen[versions[i]] {
			t.Fatalf("each concurrent revision needs its own version: %v %v", errs[i], versions)
		}
		seen[versions[i]] = true
	}
	history, err := env.Assignments.History(ctx, alice, task.ID, nil)
	if err != nil || len(history) != workers+1 {
		t.Fatalf("expected %d versions, got %d %v", workers+1, len(history), err)
	}
	current := 0
	for _, item := range history {
		if item.IsCurrent {
			current++
		}
	}
	if current != 1 || !history[0].IsCurrent || history[0].Version != workers+1 {
		t.Fatalf("exactly the latest version must be current: %+v", history)
	}

	if _, err := env.Assignments.Grade(ctx, teacher, history[0].ID, assignment.GradeInput{Score: 70}); err != nil {
		t.Fatal(err)
	}
	if _, err := env.Assignments.Submit(ctx, alice, task.ID, assignment.SubmitInput{IdempotencyKey: "late-change", Text: "Ganti"}); !fault.HasCode(err, "assignment.already_graded") {
		t.Fatalf("graded submissions cannot be replaced, got %v", err)
	}
	if replay, err := env.Assignments.Submit(ctx, alice, task.ID, assignment.SubmitInput{IdempotencyKey: "same", Text: "Jawaban"}); err != nil || replay.ID != ids[0] {
		t.Fatalf("a replay after grading still returns the stored submission: %v %v", replay.ID, err)
	}
}
