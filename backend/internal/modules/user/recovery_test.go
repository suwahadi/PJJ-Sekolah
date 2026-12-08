package user_test

import (
	"context"
	"testing"
	"time"

	"pjj/internal/app/apptest"
	"pjj/internal/modules/user"
)

func TestStuckImportsAreMarkedFailed(t *testing.T) {
	env := apptest.New(t)
	ctx := context.Background()
	preview, err := env.Users.PreviewImport(ctx, env.Admin, user.EntityTeachers, "guru.csv", []byte("nip,full_name,gender\n1980.01,Budi,L\n"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := env.Users.CommitImport(ctx, preview.ID); err != nil {
		t.Fatal(err)
	}

	env.Clock.Advance(10 * time.Minute)
	recovered, err := env.Users.RecoverStuckImports(ctx)
	if err != nil || recovered != 0 {
		t.Fatalf("a recent commit must not be failed, got %d %v", recovered, err)
	}

	env.Clock.Advance(time.Hour)
	recovered, err = env.Users.RecoverStuckImports(ctx)
	if err != nil || recovered != 1 {
		t.Fatalf("expected one stuck import failed, got %d %v", recovered, err)
	}
	job, err := env.Users.Import(ctx, preview.ID)
	if err != nil || job.Status != user.StatusFailed || job.FailureCode == nil || *job.FailureCode != "import.interrupted" {
		t.Fatalf("expected interrupted import, got %+v %v", job, err)
	}
	if err := env.Users.RunImport(ctx, preview.ID); err != nil {
		t.Fatal(err)
	}
	if job, _ := env.Users.Import(ctx, preview.ID); job.Status != user.StatusFailed {
		t.Fatalf("a late retry must not commit a failed import, got %s", job.Status)
	}
}
