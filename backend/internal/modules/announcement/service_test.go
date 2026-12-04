package announcement_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"

	"pjj/internal/app/apptest"
	"pjj/internal/modules/announcement"
	"pjj/internal/platform/access"
	"pjj/internal/platform/database"
	"pjj/internal/platform/fault"
)

func feedIDs(t *testing.T, env *apptest.Env, actor access.Actor, pinned *bool) []uuid.UUID {
	t.Helper()
	items, err := env.Announcements.List(context.Background(), actor, announcement.Filter{Pinned: pinned}, database.Page{Limit: 50})
	if err != nil {
		t.Fatal(err)
	}
	ids := make([]uuid.UUID, len(items))
	for i, item := range items {
		ids[i] = item.ID
	}
	return ids
}

func has(ids []uuid.UUID, id uuid.UUID) bool {
	for _, candidate := range ids {
		if candidate == id {
			return true
		}
	}
	return false
}

func expectCode(t *testing.T, err error, code string) {
	t.Helper()
	if !fault.HasCode(err, code) {
		t.Fatalf("expected %s, got %v", code, err)
	}
}

func expectField(t *testing.T, err error, field, code string) {
	t.Helper()
	e, ok := fault.As(err)
	if !ok || e.Fields[field] != code {
		t.Fatalf("expected %s on %s, got %v", code, field, err)
	}
}

func TestAudiencesAndWindows(t *testing.T) {
	env := apptest.New(t)
	ctx := context.Background()
	school := env.School(t)
	teacher, other := school.Teacher(t), school.Teacher(t)
	room, otherRoom := school.Room(t, teacher, 1), school.Room(t, other, 1)
	student, outsider := room.Students[0], otherRoom.Students[0]
	now := env.Clock.Now()

	everyone, err := env.Announcements.Create(ctx, env.Admin, announcement.Input{Title: "Libur", Body: "Sekolah libur.", Audience: announcement.AudienceAll, Pinned: true})
	if err != nil {
		t.Fatal(err)
	}
	staffOnly, err := env.Announcements.Create(ctx, env.Admin, announcement.Input{Title: "Rapat", Body: "Rapat guru.", Audience: announcement.AudienceTeachers})
	if err != nil {
		t.Fatal(err)
	}
	until := now.Add(2 * time.Hour)
	roomNews, err := env.Announcements.Create(ctx, teacher, announcement.Input{
		Title: "Ulangan", Body: "Besok ulangan.", Audience: announcement.AudienceClassrooms, TargetIDs: []uuid.UUID{room.ID, room.ID}, VisibleUntil: &until,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(roomNews.Targets) != 1 || roomNews.Targets[0].ID() != room.ID || roomNews.Targets[0].SubjectName == nil {
		t.Fatalf("targets must be deduplicated and named: %+v", roomNews.Targets)
	}
	later := now.Add(time.Hour)
	scheduled, err := env.Announcements.Create(ctx, env.Admin, announcement.Input{Title: "Nanti", Body: "Terjadwal.", Audience: announcement.AudienceStudents, VisibleFrom: &later})
	if err != nil {
		t.Fatal(err)
	}

	studentFeed := feedIDs(t, env, student, nil)
	if !has(studentFeed, everyone.ID) || !has(studentFeed, roomNews.ID) || has(studentFeed, staffOnly.ID) || has(studentFeed, scheduled.ID) {
		t.Fatalf("unexpected student feed %v", studentFeed)
	}
	outsiderFeed := feedIDs(t, env, outsider, nil)
	if has(outsiderFeed, roomNews.ID) {
		t.Fatal("room announcements must stay inside the room")
	}
	if _, err := env.Announcements.Get(ctx, outsider, roomNews.ID); !fault.HasCode(err, fault.ErrNotFound.Code) {
		t.Fatalf("outsider must not open room announcement, got %v", err)
	}
	if teacherFeed := feedIDs(t, env, other, nil); !has(teacherFeed, staffOnly.ID) || has(teacherFeed, roomNews.ID) {
		t.Fatalf("unexpected teacher feed %v", teacherFeed)
	}
	pinned := true
	if pinnedFeed := feedIDs(t, env, student, &pinned); len(pinnedFeed) != 1 || pinnedFeed[0] != everyone.ID {
		t.Fatalf("pinned filter failed: %v", pinnedFeed)
	}

	env.Clock.Advance(90 * time.Minute)
	studentFeed = feedIDs(t, env, student, nil)
	if !has(studentFeed, scheduled.ID) {
		t.Fatal("scheduled announcement must appear once visible")
	}
	env.Clock.Advance(time.Hour)
	if studentFeed = feedIDs(t, env, student, nil); has(studentFeed, roomNews.ID) {
		t.Fatal("expired announcement must leave the feed")
	}
	if _, err := env.Announcements.Get(ctx, student, roomNews.ID); !fault.HasCode(err, fault.ErrNotFound.Code) {
		t.Fatalf("expired announcement must be hidden, got %v", err)
	}
	managed, err := env.Announcements.List(ctx, teacher, announcement.Filter{Scope: announcement.ScopeManaged}, database.Page{Limit: 50})
	if err != nil {
		t.Fatal(err)
	}
	if len(managed) != 1 || managed[0].ID != roomNews.ID || managed[0].State(env.Clock.Now()) != announcement.StateExpired {
		t.Fatalf("teacher must manage only own announcements: %+v", managed)
	}
	if _, err := env.Announcements.List(ctx, student, announcement.Filter{Scope: announcement.ScopeManaged}, database.Page{Limit: 50}); !fault.HasCode(err, fault.ErrForbidden.Code) {
		t.Fatalf("students cannot manage announcements, got %v", err)
	}
}

func TestAuthoringRules(t *testing.T) {
	env := apptest.New(t)
	ctx := context.Background()
	school := env.School(t)
	teacher, homeroom := school.Teacher(t), school.Teacher(t)
	room, otherRoom := school.Room(t, teacher, 1), school.Room(t, homeroom, 1)

	_, err := env.Announcements.Create(ctx, teacher, announcement.Input{Title: "Umum", Body: "Isi", Audience: announcement.AudienceAll})
	expectCode(t, err, "announcement.audience_forbidden")
	_, err = env.Announcements.Create(ctx, teacher, announcement.Input{Title: "Lain", Body: "Isi", Audience: announcement.AudienceClassrooms, TargetIDs: []uuid.UUID{otherRoom.ID}})
	expectField(t, err, "target_ids", "announcement.targets_invalid")
	_, err = env.Announcements.Create(ctx, homeroom, announcement.Input{Title: "Kelas", Body: "Isi", Audience: announcement.AudienceClasses, TargetIDs: []uuid.UUID{otherRoom.ClassID}})
	expectCode(t, err, "announcement.audience_forbidden")
	_, err = env.Announcements.Create(ctx, env.Admin, announcement.Input{Title: "Kelas", Body: "Isi", Audience: announcement.AudienceClasses})
	expectField(t, err, "target_ids", "announcement.targets_invalid")
	_, err = env.Announcements.Create(ctx, env.Admin, announcement.Input{Title: "Kelas", Body: "Isi", Audience: announcement.AudienceClasses, TargetIDs: []uuid.UUID{uuid.New()}})
	expectField(t, err, "target_ids", "announcement.targets_invalid")
	_, err = env.Announcements.Create(ctx, env.Admin, announcement.Input{Title: "Aneh", Body: "Isi", Audience: "parents"})
	expectField(t, err, "audience", "announcement.audience_invalid")
	from := env.Clock.Now()
	_, err = env.Announcements.Create(ctx, env.Admin, announcement.Input{Title: "Waktu", Body: "Isi", Audience: announcement.AudienceAll, VisibleFrom: &from, VisibleUntil: &from})
	expectField(t, err, "visible_until", "announcement.window_invalid")

	if _, err := env.Academic.SetHomeroom(ctx, env.Admin, otherRoom.ClassID, &homeroom.UserID); err != nil {
		t.Fatal(err)
	}
	classNews, err := env.Announcements.Create(ctx, homeroom, announcement.Input{
		Title: "Wali", Body: "Rapat orang tua.", Audience: announcement.AudienceClasses, TargetIDs: []uuid.UUID{otherRoom.ClassID},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !has(feedIDs(t, env, otherRoom.Students[0], nil), classNews.ID) || has(feedIDs(t, env, room.Students[0], nil), classNews.ID) {
		t.Fatal("class announcements must reach only that class")
	}

	_, err = env.Announcements.Update(ctx, teacher, classNews.ID, announcement.Input{Title: "Ubah", Body: "Isi", Audience: announcement.AudienceClasses, TargetIDs: []uuid.UUID{otherRoom.ClassID}})
	expectCode(t, err, "announcement.not_author")
	updated, err := env.Announcements.Update(ctx, homeroom, classNews.ID, announcement.Input{
		Title: "Wali (ubah)", Body: "Rapat diundur.", Audience: announcement.AudienceClasses, TargetIDs: []uuid.UUID{otherRoom.ClassID}, Pinned: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if updated.Title != "Wali (ubah)" || !updated.Pinned || !updated.VisibleFrom.Equal(classNews.VisibleFrom) {
		t.Fatalf("update must keep the original start: %+v", updated)
	}
	expectCode(t, env.Announcements.Delete(ctx, teacher, classNews.ID), "announcement.not_author")
	if err := env.Announcements.Delete(ctx, env.Admin, classNews.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := env.Announcements.Get(ctx, env.Admin, classNews.ID); !fault.HasCode(err, fault.ErrNotFound.Code) {
		t.Fatalf("deleted announcement must be gone, got %v", err)
	}
}
