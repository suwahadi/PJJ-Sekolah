package material_test

import (
	"bytes"
	"context"
	"testing"
	"time"

	"github.com/google/uuid"

	"pjj/internal/app/apptest"
	"pjj/internal/modules/material"
	"pjj/internal/modules/upload"
	"pjj/internal/platform/fault"
)

var pdf = []byte("%PDF-1.4\n1 0 obj\n<<>>\nendobj\ntrailer\n<<>>\n%%EOF\n")

func TestMeetingVisibilityAndViews(t *testing.T) {
	env := apptest.New(t)
	ctx := context.Background()
	school := env.School(t)
	teacher := school.Teacher(t)
	room := school.Room(t, teacher, 2)
	student := room.Students[0]
	outsider := school.Teacher(t)

	file, err := env.Uploads.Upload(ctx, teacher, upload.PurposeMaterial, "modul.pdf", bytes.NewReader(pdf))
	if err != nil {
		t.Fatal(err)
	}
	draft, err := env.Materials.Create(ctx, teacher, room.ID, material.MeetingInput{
		Title: "Pecahan", Content: "Materi $\\frac{1}{2}$", VideoURL: "https://youtu.be/dQw4w9WgXcQ", Status: material.StatusDraft,
		AttachmentIDs: []uuid.UUID{file.ID},
	})
	if err != nil {
		t.Fatal(err)
	}
	if draft.Number != 1 || draft.YouTubeID == nil || *draft.YouTubeID != "dQw4w9WgXcQ" || len(draft.Attachments) != 1 {
		t.Fatalf("unexpected meeting %+v", draft)
	}
	if _, err := env.Materials.Create(ctx, teacher, room.ID, material.MeetingInput{Title: "Video", VideoURL: "https://vimeo.com/1", Status: material.StatusDraft}); err == nil {
		t.Fatal("non-YouTube video must be rejected")
	}
	if _, err := env.Materials.Create(ctx, outsider, room.ID, material.MeetingInput{Title: "X", Status: material.StatusDraft}); !fault.HasCode(err, fault.ErrNotFound.Code) {
		t.Fatalf("teacher of another classroom must not see the classroom, got %v", err)
	}
	if _, err := env.Materials.Create(ctx, student, room.ID, material.MeetingInput{Title: "X", Status: material.StatusDraft}); !fault.HasCode(err, fault.ErrForbidden.Code) {
		t.Fatalf("student must not create meetings, got %v", err)
	}

	listed, err := env.Materials.List(ctx, student, room.ID)
	if err != nil || len(listed) != 0 {
		t.Fatalf("students must not see drafts, got %d %v", len(listed), err)
	}
	if _, err := env.Uploads.DownloadURL(ctx, student, file.ID, false); !fault.HasCode(err, fault.ErrNotFound.Code) {
		t.Fatalf("draft attachment must stay private, got %v", err)
	}

	publishAt := env.Clock.Now().Add(time.Hour)
	if _, err := env.Materials.Update(ctx, teacher, draft.ID, material.MeetingInput{
		Title: "Pecahan", Content: draft.Content, VideoURL: "dQw4w9WgXcQ", Status: material.StatusPublished, PublishAt: &publishAt,
		AttachmentIDs: []uuid.UUID{file.ID},
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := env.Materials.Get(ctx, student, draft.ID); !fault.HasCode(err, fault.ErrNotFound.Code) {
		t.Fatalf("scheduled meeting must stay hidden, got %v", err)
	}
	env.Clock.Advance(2 * time.Hour)
	if _, err := env.Materials.Get(ctx, student, draft.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := env.Materials.Get(ctx, student, draft.ID); err != nil {
		t.Fatal(err)
	}
	url, err := env.Uploads.DownloadURL(ctx, student, file.ID, true)
	if err != nil || url == "" {
		t.Fatalf("published attachment must be downloadable, got %q %v", url, err)
	}
	listed, err = env.Materials.List(ctx, student, room.ID)
	if err != nil || len(listed) != 1 || !listed[0].Viewed {
		t.Fatalf("expected one viewed meeting, got %+v %v", listed, err)
	}
	views, err := env.Materials.Views(ctx, teacher, draft.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(views) != 2 || views[0].ViewCount+views[1].ViewCount != 2 {
		t.Fatalf("expected two views from one student, got %+v", views)
	}
	if _, err := env.Materials.Create(ctx, teacher, room.ID, material.MeetingInput{Number: &draft.Number, Title: "Duplikat", Status: material.StatusDraft}); !fault.HasCode(err, "material.number_taken") {
		t.Fatalf("expected number conflict, got %v", err)
	}
}
