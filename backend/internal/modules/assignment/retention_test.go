package assignment_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"

	"pjj/internal/app/apptest"
	"pjj/internal/modules/assignment"
	"pjj/internal/modules/audit"
	"pjj/internal/modules/setting"
	"pjj/internal/platform/database"
)

func submissionFileCount(t *testing.T, env *apptest.Env) int {
	t.Helper()
	var count int
	if err := env.DB.Pool().QueryRow(context.Background(), "SELECT count(*) FROM submission_files").Scan(&count); err != nil {
		t.Fatal(err)
	}
	return count
}

func TestOldSubmissionFilesFollowRetention(t *testing.T) {
	env := apptest.New(t)
	ctx := context.Background()
	school := env.School(t)
	teacher := school.Teacher(t)
	room := school.Room(t, teacher, 1)
	student := room.Students[0]
	task, err := env.Assignments.Create(ctx, teacher, room.ID, assignment.Input{
		Title: "Laporan", DueAt: env.Clock.Now().Add(time.Hour), MaxScore: 100, SubmissionType: assignment.TypeFile,
		Status: assignment.StatusPublished,
	})
	if err != nil {
		t.Fatal(err)
	}
	fileID := uploadPDF(t, env, student, "lama")
	submission, err := env.Assignments.Submit(ctx, student, task.ID, assignment.SubmitInput{IdempotencyKey: "r1", FileIDs: []uuid.UUID{fileID}})
	if err != nil {
		t.Fatal(err)
	}
	file, err := env.Uploads.Get(ctx, fileID)
	if err != nil {
		t.Fatal(err)
	}

	if removed, err := env.Assignments.PurgeExpiredFiles(ctx); err != nil || removed != 0 {
		t.Fatalf("retention is off by default: %v %d", err, removed)
	}
	env.SetSetting(t, setting.GroupRetention, setting.KeyRetentionSubmissionYears, 1)
	_, err = env.DB.Pool().Exec(ctx, `UPDATE academic_years y SET starts_on = $1, ends_on = $2
		FROM semesters m, classrooms c WHERE c.id = $3 AND m.id = c.semester_id AND y.id = m.academic_year_id`,
		env.Clock.Now().AddDate(-3, 0, 0), env.Clock.Now().AddDate(-2, 0, 0), room.ID)
	if err != nil {
		t.Fatal(err)
	}
	if removed, err := env.Assignments.PurgeExpiredFiles(ctx); err != nil || removed != 0 {
		t.Fatalf("files stay while grades are unlocked: %v %d", err, removed)
	}
	if _, err := env.DB.Pool().Exec(ctx, `UPDATE semesters m SET grades_locked_at = $1 FROM classrooms c WHERE c.id = $2 AND m.id = c.semester_id`,
		env.Clock.Now(), room.ID); err != nil {
		t.Fatal(err)
	}
	if removed, err := env.Assignments.PurgeExpiredFiles(ctx); err != nil || removed != 1 {
		t.Fatalf("expired submission files are released: %v %d", err, removed)
	}
	if submissionFileCount(t, env) != 0 {
		t.Fatal("submission file links must be removed")
	}
	kept, err := env.Assignments.History(ctx, student, task.ID, nil)
	if err != nil || len(kept) != 1 || kept[0].ID != submission.ID {
		t.Fatalf("submission metadata stays: %v %+v", err, kept)
	}

	entity := "submission"
	logs, err := env.Audit.List(ctx, audit.Filter{Entity: &entity}, database.Page{Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	purges := 0
	for _, entry := range logs {
		if entry.Action == "submission.files_purged" {
			purges++
		}
	}
	if purges != 1 {
		t.Fatalf("each run writes one audit entry, got %d", purges)
	}

	env.Clock.Advance(15 * 24 * time.Hour)
	if _, err := env.Uploads.PurgeDetached(ctx); err != nil {
		t.Fatal(err)
	}
	if env.Files.Has(file.ObjectKey) {
		t.Fatal("released objects are removed by the detached file purge")
	}
}
