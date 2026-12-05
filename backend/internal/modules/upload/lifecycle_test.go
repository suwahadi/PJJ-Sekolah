package upload_test

import (
	"bytes"
	"context"
	"testing"
	"time"

	"github.com/google/uuid"

	"pjj/internal/app/apptest"
	"pjj/internal/modules/material"
	"pjj/internal/modules/setting"
	"pjj/internal/modules/upload"
	"pjj/internal/platform/fault"
)

func TestBrandingFilesSurviveOrphanPurge(t *testing.T) {
	env := apptest.New(t)
	ctx := context.Background()

	logo, err := env.Uploads.Upload(ctx, env.Admin, upload.PurposeBranding, "logo.png", bytes.NewReader(pngBytes(t)))
	if err != nil {
		t.Fatal(err)
	}
	env.SetSetting(t, setting.GroupBranding, setting.KeyLogo, logo.ID.String())

	env.Clock.Advance(25 * time.Hour)
	if _, err := env.Uploads.PurgeOrphans(ctx); err != nil {
		t.Fatal(err)
	}
	if !env.Files.Has(logo.ObjectKey) {
		t.Fatal("a saved logo must not be purged as an orphan")
	}

	replacement, err := env.Uploads.Upload(ctx, env.Admin, upload.PurposeBranding, "logo-baru.png", bytes.NewReader(pngBytes(t)))
	if err != nil {
		t.Fatal(err)
	}
	env.SetSetting(t, setting.GroupBranding, setting.KeyLogo, replacement.ID.String())
	env.Clock.Advance(15 * 24 * time.Hour)
	if _, err := env.Uploads.PurgeDetached(ctx); err != nil {
		t.Fatal(err)
	}
	if env.Files.Has(logo.ObjectKey) {
		t.Fatal("a replaced logo must be purged after the grace period")
	}
	if !env.Files.Has(replacement.ObjectKey) {
		t.Fatal("the current logo must stay")
	}
}

func TestDetachedMaterialFilesArePurgedAfterGrace(t *testing.T) {
	env := apptest.New(t)
	ctx := context.Background()
	school := env.School(t)
	teacher := school.Teacher(t)
	room := school.Room(t, teacher, 1)

	kept, err := env.Uploads.Upload(ctx, teacher, upload.PurposeMaterial, "tetap.docx", bytes.NewReader(docxBytes(t, false)))
	if err != nil {
		t.Fatal(err)
	}
	dropped, err := env.Uploads.Upload(ctx, teacher, upload.PurposeMaterial, "buang.docx", bytes.NewReader(docxBytes(t, false)))
	if err != nil {
		t.Fatal(err)
	}
	meeting, err := env.Materials.Create(ctx, teacher, room.ID, material.MeetingInput{
		Title: "Bab 1", Status: material.StatusDraft, AttachmentIDs: []uuid.UUID{kept.ID, dropped.ID},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := env.Materials.Update(ctx, teacher, meeting.ID, material.MeetingInput{
		Title: "Bab 1", Status: material.StatusDraft, AttachmentIDs: []uuid.UUID{kept.ID},
	}); err != nil {
		t.Fatal(err)
	}

	env.Clock.Advance(3 * 24 * time.Hour)
	removed, err := env.Uploads.PurgeDetached(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if removed != 0 || !env.Files.Has(dropped.ObjectKey) {
		t.Fatalf("detached files must survive the grace period, removed %d", removed)
	}

	env.Clock.Advance(12 * 24 * time.Hour)
	removed, err = env.Uploads.PurgeDetached(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if removed != 1 || env.Files.Has(dropped.ObjectKey) || !env.Files.Has(kept.ObjectKey) {
		t.Fatalf("only the detached file must be purged, removed %d", removed)
	}
	if _, err := env.Uploads.Claim(ctx, teacher, upload.PurposeMaterial, []uuid.UUID{dropped.ID}); !fault.HasCode(err, "upload.file_unavailable") {
		t.Fatalf("a purged file must not be claimable, got %v", err)
	}
}

func TestStaleUnattachedFilesCannotBeClaimed(t *testing.T) {
	env := apptest.New(t)
	ctx := context.Background()
	school := env.School(t)
	teacher := school.Teacher(t)

	file, err := env.Uploads.Upload(ctx, teacher, upload.PurposeMaterial, "lama.docx", bytes.NewReader(docxBytes(t, false)))
	if err != nil {
		t.Fatal(err)
	}
	env.Clock.Advance(23*time.Hour + 30*time.Minute)
	if _, err := env.Uploads.Claim(ctx, teacher, upload.PurposeMaterial, []uuid.UUID{file.ID}); !fault.HasCode(err, "upload.file_unavailable") {
		t.Fatalf("a file about to be purged must not be claimable, got %v", err)
	}
}

func TestPendingUploadQuota(t *testing.T) {
	env := apptest.New(t)
	ctx := context.Background()
	school := env.School(t)
	teacher := school.Teacher(t)
	env.SetSetting(t, setting.GroupUpload, setting.KeyMaxPendingUploads, 2)

	for range 2 {
		if _, err := env.Uploads.Upload(ctx, teacher, upload.PurposeMaterial, "a.docx", bytes.NewReader(docxBytes(t, false))); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := env.Uploads.Upload(ctx, teacher, upload.PurposeMaterial, "c.docx", bytes.NewReader(docxBytes(t, false))); !fault.HasCode(err, "upload.too_many_pending") {
		t.Fatalf("expected pending quota error, got %v", err)
	}
	env.Clock.Advance(25 * time.Hour)
	if _, err := env.Uploads.Upload(ctx, teacher, upload.PurposeMaterial, "d.docx", bytes.NewReader(docxBytes(t, false))); err != nil {
		t.Fatalf("expired pending files must not count, got %v", err)
	}
}
