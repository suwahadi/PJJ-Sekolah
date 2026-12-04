package schedule_test

import (
	"context"
	"testing"
	"time"

	"pjj/internal/app/apptest"
	"pjj/internal/modules/schedule"
	"pjj/internal/platform/fault"
)

func TestScheduleConflictsAndToday(t *testing.T) {
	env := apptest.New(t)
	ctx := context.Background()
	school := env.School(t)
	teacher := school.Teacher(t)
	other := school.Teacher(t)
	roomA := school.Room(t, teacher, 1)
	roomB := school.Room(t, teacher, 1)
	roomC := school.Room(t, other, 0)

	first, err := env.Schedules.Create(ctx, teacher, roomA.ID, schedule.Input{Weekday: 1, Start: "09:05", End: "10:00", MeetingURL: "https://meet.google.com/abc-defg-hij"})
	if err != nil {
		t.Fatal(err)
	}
	if first.Start.String() != "09:05" || first.End.String() != "10:00" {
		t.Fatalf("unexpected schedule %+v", first)
	}
	if _, err := env.Schedules.Create(ctx, teacher, roomB.ID, schedule.Input{Weekday: 1, Start: "09:30", End: "10:30"}); !fault.HasCode(err, "schedule.teacher_conflict") {
		t.Fatalf("expected teacher conflict, got %v", err)
	}
	if _, err := env.Schedules.Create(ctx, teacher, roomB.ID, schedule.Input{Weekday: 1, Start: "10:00", End: "11:00"}); err != nil {
		t.Fatalf("back-to-back slots must be allowed, got %v", err)
	}
	if _, err := env.Schedules.Create(ctx, other, roomC.ID, schedule.Input{Weekday: 1, Start: "09:00", End: "09:30"}); err != nil {
		t.Fatalf("different teacher and class must be allowed, got %v", err)
	}
	if _, err := env.Schedules.Create(ctx, teacher, roomA.ID, schedule.Input{Weekday: 1, Start: "09:50", End: "10:10"}); err == nil {
		t.Fatal("overlap in the same class must be rejected")
	}
	if _, err := env.Schedules.Create(ctx, teacher, roomA.ID, schedule.Input{Weekday: 8, Start: "11:00", End: "10:00", MeetingURL: "http://zoom.us/x"}); err == nil {
		t.Fatal("invalid weekday, range and insecure link must be rejected")
	}
	if _, err := env.Schedules.Update(ctx, teacher, first.ID, schedule.Input{Weekday: 1, Start: "09:00", End: "09:55", MeetingURL: "https://meet.google.com/abc-defg-hij"}); err != nil {
		t.Fatalf("updating a slot must ignore itself, got %v", err)
	}

	today, err := env.Schedules.Today(ctx, roomA.Students[0])
	if err != nil {
		t.Fatal(err)
	}
	if len(today) != 1 || !today[0].CanJoin || today[0].SubjectName != "Matematika" {
		t.Fatalf("expected joinable schedule, got %+v", today)
	}
	wantStart := time.Date(2026, 12, 7, 2, 0, 0, 0, time.UTC)
	if !today[0].StartsAt.Equal(wantStart) || !today[0].JoinOpensAt.Equal(wantStart.Add(-10*time.Minute)) {
		t.Fatalf("times must be converted from the school time zone, got %+v", today[0])
	}
	teacherToday, err := env.Schedules.Today(ctx, teacher)
	if err != nil || len(teacherToday) != 2 {
		t.Fatalf("teacher must see both slots, got %d %v", len(teacherToday), err)
	}
	env.Clock.Advance(time.Hour)
	later, err := env.Schedules.Today(ctx, roomA.Students[0])
	if err != nil || later[0].CanJoin {
		t.Fatalf("join must close after the slot ends, got %+v %v", later, err)
	}
	if err := env.Schedules.Delete(ctx, roomA.Students[0], first.ID); !fault.HasCode(err, fault.ErrForbidden.Code) {
		t.Fatalf("students must not delete schedules, got %v", err)
	}
}
