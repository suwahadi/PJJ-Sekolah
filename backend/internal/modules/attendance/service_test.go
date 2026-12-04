package attendance_test

import (
	"context"
	"testing"
	"time"

	"pjj/internal/app/apptest"
	"pjj/internal/modules/attendance"
	"pjj/internal/modules/audit"
	"pjj/internal/modules/material"
	"pjj/internal/platform/database"
	"pjj/internal/platform/fault"
)

func TestAttendanceLifecycle(t *testing.T) {
	env := apptest.New(t)
	ctx := context.Background()
	school := env.School(t)
	teacher := school.Teacher(t)
	room := school.Room(t, teacher, 3)
	present, late, absent := room.Students[0], room.Students[1], room.Students[2]

	meeting, err := env.Materials.Create(ctx, teacher, room.ID, material.MeetingInput{Title: "Pertemuan 1", Status: material.StatusPublished})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := env.Attendance.Open(ctx, present, meeting.ID, attendance.OpenInput{}); !fault.HasCode(err, fault.ErrForbidden.Code) {
		t.Fatalf("students must not open attendance, got %v", err)
	}
	session, err := env.Attendance.Open(ctx, teacher, meeting.ID, attendance.OpenInput{})
	if err != nil {
		t.Fatal(err)
	}
	if got := session.ClosesAt.Sub(session.OpensAt); got != time.Hour {
		t.Fatalf("default duration must come from settings, got %s", got)
	}
	if _, err := env.Attendance.Open(ctx, teacher, meeting.ID, attendance.OpenInput{}); !fault.HasCode(err, "attendance.already_open") {
		t.Fatalf("expected already open, got %v", err)
	}

	env.Clock.Advance(5 * time.Minute)
	first, err := env.Attendance.CheckIn(ctx, present, session.ID)
	if err != nil {
		t.Fatal(err)
	}
	again, err := env.Attendance.CheckIn(ctx, present, session.ID)
	if err != nil || again.ID != first.ID {
		t.Fatalf("check-in must be idempotent, got %v %v", again, err)
	}
	if !first.RecordedAt.Equal(env.Clock.Now()) || first.Status != attendance.StatusPresent || first.Source != attendance.SourceSelf {
		t.Fatalf("check-in must use server time, got %+v", first)
	}

	view, err := env.Attendance.Get(ctx, teacher, session.ID)
	if err != nil || len(view.Roster) != 3 || !view.Open {
		t.Fatalf("teacher must see the roster, got %+v %v", view, err)
	}
	mine, err := env.Attendance.ForMeeting(ctx, present, meeting.ID)
	if err != nil || mine.Mine == nil || mine.Roster != nil {
		t.Fatalf("student must only see their own record, got %+v %v", mine, err)
	}

	excused, err := env.Attendance.SetStudent(ctx, teacher, session.ID, late.UserID, attendance.Change{Status: attendance.StatusSick, Note: "Surat dokter"})
	if err != nil {
		t.Fatal(err)
	}
	closed, err := env.Attendance.Close(ctx, teacher, session.ID)
	if err != nil || closed.FinalizedAt == nil {
		t.Fatalf("close must finalize, got %+v %v", closed, err)
	}
	if _, err := env.Attendance.CheckIn(ctx, absent, session.ID); !fault.HasCode(err, "attendance.not_open") {
		t.Fatalf("check-in after close must fail, got %v", err)
	}
	view, err = env.Attendance.Get(ctx, teacher, session.ID)
	if err != nil {
		t.Fatal(err)
	}
	statuses := map[string]string{}
	for _, entry := range view.Roster {
		statuses[entry.StudentID.String()] = entry.Record.Status + "/" + entry.Record.Source
	}
	if statuses[absent.UserID.String()] != "absent/system" || statuses[late.UserID.String()] != "sick/teacher" || statuses[present.UserID.String()] != "present/self" {
		t.Fatalf("unexpected final statuses %v", statuses)
	}

	corrected, err := env.Attendance.UpdateRecord(ctx, teacher, excused.ID, attendance.Change{Status: attendance.StatusExcused})
	if err != nil || corrected.Status != attendance.StatusExcused || corrected.ID != excused.ID {
		t.Fatalf("teacher must correct records, got %+v %v", corrected, err)
	}
	entity := "attendance_record"
	logs, err := env.Audit.List(ctx, audit.Filter{Entity: &entity}, database.Page{Limit: 10})
	if err != nil || len(logs) != 2 {
		t.Fatalf("expected two audit entries, got %d %v", len(logs), err)
	}
}

func TestFinalizeDueSessions(t *testing.T) {
	env := apptest.New(t)
	ctx := context.Background()
	school := env.School(t)
	teacher := school.Teacher(t)
	room := school.Room(t, teacher, 2)
	meeting, err := env.Materials.Create(ctx, teacher, room.ID, material.MeetingInput{Title: "Pertemuan 1", Status: material.StatusPublished})
	if err != nil {
		t.Fatal(err)
	}
	closes := env.Clock.Now().Add(10 * time.Minute)
	session, err := env.Attendance.Open(ctx, teacher, meeting.ID, attendance.OpenInput{ClosesAt: &closes})
	if err != nil {
		t.Fatal(err)
	}
	if n, err := env.Attendance.FinalizeDue(ctx); err != nil || n != 0 {
		t.Fatalf("open sessions must not finalize, got %d %v", n, err)
	}
	env.Clock.Advance(11 * time.Minute)
	for range 2 {
		if _, err := env.Attendance.FinalizeDue(ctx); err != nil {
			t.Fatal(err)
		}
	}
	view, err := env.Attendance.Get(ctx, teacher, session.ID)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range view.Roster {
		if entry.Record == nil || entry.Record.Status != attendance.StatusAbsent || !entry.Record.RecordedAt.Equal(closes) {
			t.Fatalf("expected absent at close time, got %+v", entry.Record)
		}
	}
}
