package grading_test

import (
	"bytes"
	"context"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"pjj/internal/app/apptest"
	"pjj/internal/modules/assignment"
	"pjj/internal/modules/attendance"
	"pjj/internal/modules/audit"
	"pjj/internal/modules/grading"
	"pjj/internal/modules/material"
	"pjj/internal/modules/questionbank"
	"pjj/internal/modules/quiz"
	"pjj/internal/modules/setting"
	"pjj/internal/platform/database"
	"pjj/internal/platform/fault"
	"pjj/internal/platform/sheet"
)

func find(t *testing.T, recap grading.Recap, id uuid.UUID) grading.StudentGrade {
	t.Helper()
	for _, student := range recap.Students {
		if student.StudentID == id {
			return student
		}
	}
	t.Fatalf("student %s missing from recap", id)
	return grading.StudentGrade{}
}

func TestFinalGradesLockAndExports(t *testing.T) {
	env := apptest.New(t)
	ctx := context.Background()
	school := env.School(t)
	teacher := school.Teacher(t)
	room := school.Room(t, teacher, 2)
	alice, bob := room.Students[0], room.Students[1]
	alice.SessionID = uuid.New()
	now := env.Clock.Now()

	task, err := env.Assignments.Create(ctx, teacher, room.ID, assignment.Input{
		Title: "Ringkasan", DueAt: now.Add(time.Hour), MaxScore: 50, SubmissionType: assignment.TypeText, Status: assignment.StatusPublished,
	})
	if err != nil {
		t.Fatal(err)
	}
	submission, err := env.Assignments.Submit(ctx, alice, task.ID, assignment.SubmitInput{IdempotencyKey: "s1", Text: "jawaban"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := env.Assignments.Grade(ctx, teacher, submission.ID, assignment.GradeInput{Score: 40}); err != nil {
		t.Fatal(err)
	}

	question, err := env.Questions.Create(ctx, teacher, school.SubjectID, questionbank.Input{
		Type: questionbank.TypeMCQ, Difficulty: questionbank.DifficultyEasy, Body: "1+1", Weight: 1,
		Options: []questionbank.OptionInput{{Body: "2", IsCorrect: true}, {Body: "3"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	q, err := env.Quizzes.Create(ctx, teacher, room.ID, quiz.Input{
		Title: "Kuis", OpensAt: now.Add(-time.Minute), ClosesAt: now.Add(2 * time.Hour), DurationMinutes: 10, MaxAttempts: 1,
		SelectionMode: quiz.SelectionManual, QuestionIDs: []uuid.UUID{question.ID}, Status: quiz.StatusPublished,
	})
	if err != nil {
		t.Fatal(err)
	}
	attempt, err := env.Quizzes.Start(ctx, alice, q.ID)
	if err != nil {
		t.Fatal(err)
	}
	view, err := env.Quizzes.View(ctx, alice, attempt.ID)
	if err != nil {
		t.Fatal(err)
	}
	item := view.Items[0]
	for opaque, optionID := range item.OptionMap {
		if optionID == question.Options[0].ID {
			if _, _, err := env.Quizzes.Answer(ctx, alice, attempt.ID, item.ID, quiz.AnswerInput{OptionID: &opaque, Revision: 1, IdempotencyKey: "a"}); err != nil {
				t.Fatal(err)
			}
		}
	}
	if _, err := env.Quizzes.Submit(ctx, alice, attempt.ID); err != nil {
		t.Fatal(err)
	}

	meeting, err := env.Materials.Create(ctx, teacher, room.ID, material.MeetingInput{Title: "Pertemuan 1", Status: material.StatusPublished})
	if err != nil {
		t.Fatal(err)
	}
	session, err := env.Attendance.Open(ctx, teacher, meeting.ID, attendance.OpenInput{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := env.Attendance.CheckIn(ctx, alice, session.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := env.Attendance.Close(ctx, teacher, session.ID); err != nil {
		t.Fatal(err)
	}

	recap, err := env.Grading.Recap(ctx, teacher, room.ID)
	if err != nil {
		t.Fatal(err)
	}
	a := find(t, recap, alice.UserID)
	if *a.AssignmentAvg != 80 || *a.QuizAvg != 100 || *a.AttendancePct != 100 || a.FinalScore != 92 || !a.Passed {
		t.Fatalf("unexpected grade for alice %+v", a)
	}
	b := find(t, recap, bob.UserID)
	if b.AssignmentAvg != nil || b.QuizAvg != nil || *b.AttendancePct != 0 || b.FinalScore != 0 || b.Passed {
		t.Fatalf("pending work must not count before the deadline: %+v", b)
	}
	env.Clock.Advance(3 * time.Hour)
	recap, _ = env.Grading.Recap(ctx, teacher, room.ID)
	if b = find(t, recap, bob.UserID); b.AssignmentAvg == nil || *b.AssignmentAvg != 0 || b.QuizCount != 1 {
		t.Fatalf("missed work counts as zero after the deadline: %+v", b)
	}
	own, err := env.Grading.Recap(ctx, alice, room.ID)
	if err != nil || len(own.Students) != 1 || own.Students[0].StudentID != alice.UserID {
		t.Fatalf("students only see their own grade: %v %+v", err, own.Students)
	}

	if _, err := env.Grading.SetWeights(ctx, teacher, room.ID, setting.Weights{Assignment: 50, Quiz: 50, Attendance: 10}); !fault.HasCode(err, fault.CodeValidation) {
		t.Fatalf("weights must sum to 100, got %v", err)
	}
	if _, err := env.Grading.SetWeights(ctx, alice, room.ID, setting.Weights{Assignment: 50, Quiz: 30, Attendance: 20}); err == nil {
		t.Fatal("students cannot change weights")
	}
	if _, err := env.Grading.SetWeights(ctx, teacher, room.ID, setting.Weights{Assignment: 50, Quiz: 30, Attendance: 20}); err != nil {
		t.Fatal(err)
	}
	recap, _ = env.Grading.Recap(ctx, teacher, room.ID)
	if a = find(t, recap, alice.UserID); a.FinalScore != 90 {
		t.Fatalf("new weights must apply: %+v", a)
	}

	env.Queue.Take()
	lockedSemester, err := env.Grading.LockSemester(ctx, env.Admin, school.SemesterID)
	if err != nil {
		t.Fatal(err)
	}
	snapshots := snapshotJobs(env)
	if lockedSemester.SnapshotPending != 1 || len(snapshots) != 1 {
		t.Fatalf("locking must queue one snapshot per classroom: pending %d, jobs %d", lockedSemester.SnapshotPending, len(snapshots))
	}
	pendingRecap, err := env.Grading.Recap(ctx, teacher, room.ID)
	if err != nil || pendingRecap.LockedAt == nil || find(t, pendingRecap, alice.UserID).FinalScore != 90 {
		t.Fatalf("a recap waiting for its snapshot is computed live: %v %+v", err, pendingRecap)
	}
	runSnapshots(t, env, snapshots)
	if semester, _ := env.Academic.Semester(ctx, school.SemesterID); semester.SnapshotPending != 0 {
		t.Fatalf("finished snapshots must clear the pending count, got %d", semester.SnapshotPending)
	}
	if _, err := env.Grading.LockSemester(ctx, env.Admin, school.SemesterID); !fault.HasCode(err, "academic.grades_already_locked") {
		t.Fatalf("locking twice must fail, got %v", err)
	}
	if _, err := env.Assignments.Grade(ctx, teacher, submission.ID, assignment.GradeInput{Score: 50}); !fault.HasCode(err, "grading.locked") {
		t.Fatalf("teachers cannot change grades after the lock, got %v", err)
	}
	if _, err := env.Grading.SetWeights(ctx, teacher, room.ID, setting.Weights{Assignment: 40, Quiz: 40, Attendance: 20}); !fault.HasCode(err, "grading.locked") {
		t.Fatalf("weights are locked too, got %v", err)
	}
	env.Queue.Take()
	if _, err := env.Assignments.Grade(ctx, env.Admin, submission.ID, assignment.GradeInput{Score: 50}); err != nil {
		t.Fatalf("admins can still correct grades: %v", err)
	}
	refreshes := 0
	for _, job := range env.Queue.Take() {
		if job.Kind() == "grading.refresh" {
			refreshes++
		}
	}
	if refreshes != 1 {
		t.Fatalf("an admin correction must refresh the snapshot once, got %d", refreshes)
	}
	locked, _ := env.Grading.Recap(ctx, teacher, room.ID)
	if a = find(t, locked, alice.UserID); a.FinalScore != 90 || locked.LockedAt == nil {
		t.Fatalf("locked recap must come from the snapshot: %+v", a)
	}
	if err := env.Grading.Refresh(ctx, room.ID); err != nil {
		t.Fatal(err)
	}
	locked, _ = env.Grading.Recap(ctx, teacher, room.ID)
	if a = find(t, locked, alice.UserID); a.FinalScore != 100 || a.AssignmentCount != 1 {
		t.Fatalf("refresh must apply the admin correction: %+v", a)
	}

	if _, err := env.Grading.Ledger(ctx, teacher, room.ClassID, nil); !fault.HasCode(err, fault.ErrNotFound.Code) {
		t.Fatalf("only admins and homeroom teachers see the ledger, got %v", err)
	}
	ledger, err := env.Grading.Ledger(ctx, env.Admin, room.ClassID, nil)
	if err != nil || len(ledger.Subjects) != 1 || len(ledger.Rows) != 2 {
		t.Fatalf("unexpected ledger %v %+v", err, ledger)
	}
	var buf bytes.Buffer
	if err := env.Grading.WriteLedger(ctx, &buf, ledger, grading.FormatPDF); err != nil || !strings.HasPrefix(buf.String(), "%PDF") {
		t.Fatalf("ledger pdf failed: %v", err)
	}
	buf.Reset()
	if err := env.Grading.WriteRecap(ctx, &buf, locked, grading.FormatXLSX); err != nil {
		t.Fatal(err)
	}
	rows, err := sheet.Read(buf.Bytes())
	if err != nil || len(rows) != 3 || rows[0][3] != "L/P" || rows[0][8] != "KKTP" {
		t.Fatalf("recap xlsx failed: %v %v", err, rows)
	}

	if _, err := env.Grading.UnlockSemester(ctx, env.Admin, school.SemesterID, " "); !fault.HasCode(err, fault.CodeValidation) {
		t.Fatalf("unlock needs a reason, got %v", err)
	}
	if _, err := env.Grading.UnlockSemester(ctx, env.Admin, school.SemesterID, "Koreksi nilai remedial"); err != nil {
		t.Fatal(err)
	}
	if _, err := env.Assignments.Grade(ctx, teacher, submission.ID, assignment.GradeInput{Score: 45}); err != nil {
		t.Fatalf("teachers can grade again after unlock: %v", err)
	}
	entity := "semester"
	logs, _ := env.Audit.List(ctx, audit.Filter{Entity: &entity}, database.Page{Limit: 10})
	actions := map[string]bool{}
	for _, entry := range logs {
		actions[entry.Action] = true
	}
	if !actions["academic.grades_lock"] || !actions["academic.grades_unlock"] {
		t.Fatalf("lock and unlock must be audited: %v", actions)
	}
}
