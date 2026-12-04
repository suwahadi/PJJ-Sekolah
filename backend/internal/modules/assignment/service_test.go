package assignment_test

import (
	"bytes"
	"context"
	"testing"
	"time"

	"github.com/google/uuid"

	"pjj/internal/app/apptest"
	"pjj/internal/modules/assignment"
	"pjj/internal/modules/upload"
	"pjj/internal/platform/access"
	"pjj/internal/platform/fault"
)

func pdf(body string) []byte {
	return []byte("%PDF-1.4\n" + body + "\n%%EOF\n")
}

func uploadPDF(t *testing.T, env *apptest.Env, actor access.Actor, body string) uuid.UUID {
	t.Helper()
	file, err := env.Uploads.Upload(context.Background(), actor, upload.PurposeSubmission, "jawaban.pdf", bytes.NewReader(pdf(body)))
	if err != nil {
		t.Fatal(err)
	}
	return file.ID
}

func TestAssignmentRules(t *testing.T) {
	env := apptest.New(t)
	ctx := context.Background()
	school := env.School(t)
	teacher := school.Teacher(t)
	room := school.Room(t, teacher, 2)
	if _, err := env.Assignments.Create(ctx, teacher, room.ID, assignment.Input{
		Title: "Esai", DueAt: env.Clock.Now().Add(time.Hour), MaxScore: 100, SubmissionType: assignment.TypeFile,
		AllowedTypes: []string{"exe"}, Status: assignment.StatusPublished,
	}); err == nil {
		t.Fatal("types outside the global allowlist must be rejected")
	}
	tooMany := 99
	if _, err := env.Assignments.Create(ctx, teacher, room.ID, assignment.Input{
		Title: "Esai", DueAt: env.Clock.Now().Add(time.Hour), MaxScore: 100, SubmissionType: assignment.TypeFile,
		MaxFiles: &tooMany, Status: assignment.StatusPublished,
	}); err == nil {
		t.Fatal("max files above the global cap must be rejected")
	}
	created, err := env.Assignments.Create(ctx, teacher, room.ID, assignment.Input{
		Title: "Esai", DueAt: env.Clock.Now().Add(time.Hour), MaxScore: 100, SubmissionType: assignment.TypeBoth,
		AllowedTypes: []string{".PDF", "jpeg"}, Status: assignment.StatusDraft,
	})
	if err != nil {
		t.Fatal(err)
	}
	if created.MaxFiles != 10 || created.MaxFileMB != 10 || len(created.AllowedTypes) != 2 || created.AllowedTypes[1] != "jpg" {
		t.Fatalf("defaults and normalization failed: %+v", created)
	}
	if _, err := env.Assignments.Get(ctx, room.Students[0], created.ID); !fault.HasCode(err, fault.ErrNotFound.Code) {
		t.Fatalf("draft assignments must be hidden from students, got %v", err)
	}
}

func TestSubmissionsVersionsLateAndGrading(t *testing.T) {
	env := apptest.New(t)
	ctx := context.Background()
	school := env.School(t)
	teacher := school.Teacher(t)
	room := school.Room(t, teacher, 3)
	alice, bob, carol := room.Students[0], room.Students[1], room.Students[2]
	due := env.Clock.Now().Add(time.Hour)
	maxFiles := 1
	task, err := env.Assignments.Create(ctx, teacher, room.ID, assignment.Input{
		Title: "Laporan", DueAt: due, MaxScore: 100, SubmissionType: assignment.TypeBoth, AllowedTypes: []string{"pdf"},
		MaxFiles: &maxFiles, AllowLate: false, Status: assignment.StatusPublished,
	})
	if err != nil {
		t.Fatal(err)
	}

	aliceFile := uploadPDF(t, env, alice, "same")
	if _, err := env.Assignments.Submit(ctx, alice, task.ID, assignment.SubmitInput{IdempotencyKey: "k0", FileIDs: []uuid.UUID{aliceFile}}); err == nil {
		t.Fatal("type both requires text")
	}
	first, err := env.Assignments.Submit(ctx, alice, task.ID, assignment.SubmitInput{IdempotencyKey: "k1", Text: "Versi 1", FileIDs: []uuid.UUID{aliceFile}})
	if err != nil {
		t.Fatal(err)
	}
	replay, err := env.Assignments.Submit(ctx, alice, task.ID, assignment.SubmitInput{IdempotencyKey: "k1", Text: "abaikan", FileIDs: []uuid.UUID{aliceFile}})
	if err != nil || replay.ID != first.ID || len(replay.Files) != 1 {
		t.Fatalf("replay must return the original submission, got %+v %v", replay, err)
	}
	second, err := env.Assignments.Submit(ctx, alice, task.ID, assignment.SubmitInput{IdempotencyKey: "k2", Text: "Versi 2", FileIDs: []uuid.UUID{aliceFile}})
	if err != nil || second.Version != 2 || second.IsLate {
		t.Fatalf("expected version 2, got %+v %v", second, err)
	}
	history, err := env.Assignments.History(ctx, alice, task.ID, nil)
	if err != nil || len(history) != 2 || history[0].Version != 2 || history[1].IsCurrent {
		t.Fatalf("history must keep earlier versions, got %+v %v", history, err)
	}
	if _, err := env.Assignments.Submit(ctx, bob, task.ID, assignment.SubmitInput{IdempotencyKey: "k1", Text: "x", FileIDs: []uuid.UUID{aliceFile}}); !fault.HasCode(err, "upload.file_unavailable") {
		t.Fatalf("students must not reuse another student's file, got %v", err)
	}
	bobFile := uploadPDF(t, env, bob, "same")
	if _, err := env.Assignments.Submit(ctx, bob, task.ID, assignment.SubmitInput{IdempotencyKey: "b1", Text: "Punya Bob", FileIDs: []uuid.UUID{bobFile}}); err != nil {
		t.Fatal(err)
	}

	duplicates, err := env.Assignments.Duplicates(ctx, teacher, task.ID)
	if err != nil || len(duplicates) != 1 || len(duplicates[0].Entries) != 2 {
		t.Fatalf("identical files must be flagged, got %+v %v", duplicates, err)
	}
	if url, err := env.Uploads.DownloadURL(ctx, teacher, aliceFile, false); err != nil || url == "" {
		t.Fatalf("teacher must download submission files, got %v", err)
	}
	if _, err := env.Uploads.DownloadURL(ctx, bob, aliceFile, false); !fault.HasCode(err, fault.ErrNotFound.Code) {
		t.Fatalf("students must not download others' submissions, got %v", err)
	}

	env.Clock.Set(due.Add(time.Minute))
	carolFile := uploadPDF(t, env, carol, "carol")
	if _, err := env.Assignments.Submit(ctx, carol, task.ID, assignment.SubmitInput{IdempotencyKey: "c1", Text: "Telat", FileIDs: []uuid.UUID{carolFile}}); !fault.HasCode(err, "assignment.closed") {
		t.Fatalf("late submissions must be refused, got %v", err)
	}

	roster, err := env.Assignments.Roster(ctx, teacher, task.ID)
	if err != nil || len(roster) != 3 {
		t.Fatalf("expected roster of three, got %d %v", len(roster), err)
	}
	if _, err := env.Assignments.Grade(ctx, teacher, first.ID, assignment.GradeInput{Score: 90}); !fault.HasCode(err, "assignment.submission_not_current") {
		t.Fatalf("old versions must not be graded, got %v", err)
	}
	if _, err := env.Assignments.Grade(ctx, teacher, second.ID, assignment.GradeInput{Score: 101}); err == nil {
		t.Fatal("score above max must be rejected")
	}
	result, err := env.Assignments.Grade(ctx, teacher, second.ID, assignment.GradeInput{Score: 87.5, Feedback: "Bagus"})
	if err != nil {
		t.Fatal(err)
	}
	if result.Submission.Score == nil || *result.Submission.Score != 87.5 || result.NextSubmissionID == nil {
		t.Fatalf("expected score and next submission, got %+v", result)
	}
	next, err := env.Assignments.Grade(ctx, teacher, *result.NextSubmissionID, assignment.GradeInput{Score: 70})
	if err != nil || next.NextSubmissionID != nil {
		t.Fatalf("all submissions graded, got %+v %v", next, err)
	}
	listed, err := env.Assignments.List(ctx, alice, room.ID)
	if err != nil || listed[0].MyScore == nil || *listed[0].MyScore != 87.5 {
		t.Fatalf("student must see their score, got %+v %v", listed, err)
	}
	if err := env.Assignments.Delete(ctx, teacher, task.ID); !fault.HasCode(err, "assignment.has_submissions") {
		t.Fatalf("assignments with submissions must not be deleted, got %v", err)
	}
}

func TestLateSubmissionAllowed(t *testing.T) {
	env := apptest.New(t)
	ctx := context.Background()
	school := env.School(t)
	teacher := school.Teacher(t)
	room := school.Room(t, teacher, 1)
	student := room.Students[0]
	due := env.Clock.Now().Add(time.Hour)
	task, err := env.Assignments.Create(ctx, teacher, room.ID, assignment.Input{
		Title: "Refleksi", DueAt: due, MaxScore: 10, SubmissionType: assignment.TypeText, AllowLate: true,
		Status: assignment.StatusPublished,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := env.Assignments.Submit(ctx, student, task.ID, assignment.SubmitInput{IdempotencyKey: "f", Text: "x", FileIDs: []uuid.UUID{uuid.New()}}); err == nil {
		t.Fatal("text assignments must reject files")
	}
	env.Clock.Set(due.Add(time.Hour))
	late, err := env.Assignments.Submit(ctx, student, task.ID, assignment.SubmitInput{IdempotencyKey: "l1", Text: "Terlambat"})
	if err != nil || !late.IsLate {
		t.Fatalf("late submission must be accepted and flagged, got %+v %v", late, err)
	}
	if _, err := env.Assignments.Submit(ctx, student, task.ID, assignment.SubmitInput{IdempotencyKey: "l2", Text: "Ganti"}); !fault.HasCode(err, "assignment.closed") {
		t.Fatalf("replacing after the deadline must be refused, got %v", err)
	}
}
