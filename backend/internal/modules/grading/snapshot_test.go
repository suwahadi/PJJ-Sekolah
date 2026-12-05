package grading_test

import (
	"context"
	"testing"
	"time"

	"github.com/riverqueue/river"

	"pjj/internal/app/apptest"
	"pjj/internal/modules/assignment"
	"pjj/internal/modules/grading"
)

func snapshotJobs(env *apptest.Env) []grading.SnapshotArgs {
	var out []grading.SnapshotArgs
	for _, job := range env.Queue.Take() {
		if args, ok := job.(grading.SnapshotArgs); ok {
			out = append(out, args)
		}
	}
	return out
}

func runSnapshots(t *testing.T, env *apptest.Env, jobs []grading.SnapshotArgs) {
	t.Helper()
	worker := &grading.SnapshotWorker{Service: env.Grading}
	for _, args := range jobs {
		if err := worker.Work(context.Background(), &river.Job[grading.SnapshotArgs]{Args: args}); err != nil {
			t.Fatal(err)
		}
	}
}

func TestStaleSnapshotJobsDoNothing(t *testing.T) {
	env := apptest.New(t)
	ctx := context.Background()
	school := env.School(t)
	teacher := school.Teacher(t)
	room := school.Room(t, teacher, 1)
	student := room.Students[0]

	task, err := env.Assignments.Create(ctx, teacher, room.ID, assignment.Input{
		Title: "Latihan", DueAt: env.Clock.Now().Add(time.Hour), MaxScore: 100, SubmissionType: assignment.TypeText, Status: assignment.StatusPublished,
	})
	if err != nil {
		t.Fatal(err)
	}
	submission, err := env.Assignments.Submit(ctx, student, task.ID, assignment.SubmitInput{IdempotencyKey: "s", Text: "jawaban"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := env.Assignments.Grade(ctx, teacher, submission.ID, assignment.GradeInput{Score: 60}); err != nil {
		t.Fatal(err)
	}

	env.Queue.Take()
	if _, err := env.Grading.LockSemester(ctx, env.Admin, school.SemesterID); err != nil {
		t.Fatal(err)
	}
	firstLock := snapshotJobs(env)
	if _, err := env.Grading.UnlockSemester(ctx, env.Admin, school.SemesterID, "Koreksi"); err != nil {
		t.Fatal(err)
	}
	runSnapshots(t, env, firstLock)
	if semester, _ := env.Academic.Semester(ctx, school.SemesterID); semester.SnapshotPending != 0 || semester.GradesLockedAt != nil {
		t.Fatalf("an unlocked semester has nothing pending: %+v", semester)
	}

	if _, err := env.Assignments.Grade(ctx, teacher, submission.ID, assignment.GradeInput{Score: 80}); err != nil {
		t.Fatal(err)
	}
	env.Clock.Advance(time.Minute)
	if _, err := env.Grading.LockSemester(ctx, env.Admin, school.SemesterID); err != nil {
		t.Fatal(err)
	}
	secondLock := snapshotJobs(env)
	if len(secondLock) != 1 || secondLock[0].LockedAt.Equal(firstLock[0].LockedAt) {
		t.Fatalf("a new lock must queue fresh snapshot jobs: %+v", secondLock)
	}
	runSnapshots(t, env, firstLock)
	if semester, _ := env.Academic.Semester(ctx, school.SemesterID); semester.SnapshotPending != 1 {
		t.Fatalf("a job from an earlier lock must not finish the new one, pending %d", semester.SnapshotPending)
	}
	runSnapshots(t, env, secondLock)
	semester, _ := env.Academic.Semester(ctx, school.SemesterID)
	if semester.SnapshotPending != 0 {
		t.Fatalf("snapshots of the current lock clear the pending count, got %d", semester.SnapshotPending)
	}
	recap, err := env.Grading.Recap(ctx, teacher, room.ID)
	if err != nil || len(recap.Students) != 1 || *recap.Students[0].AssignmentAvg != 80 || !recap.ComputedAt.Equal(*semester.GradesLockedAt) {
		t.Fatalf("the snapshot must hold the grades at the latest lock: %v %+v", err, recap)
	}
}
