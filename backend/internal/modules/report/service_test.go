package report_test

import (
	"bytes"
	"context"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"pjj/internal/app/apptest"
	"pjj/internal/modules/assignment"
	"pjj/internal/modules/attendance"
	"pjj/internal/modules/audit"
	"pjj/internal/modules/material"
	"pjj/internal/modules/report"
	"pjj/internal/modules/setting"
	"pjj/internal/platform/database"
	"pjj/internal/platform/fault"
	"pjj/internal/platform/sheet"
)

func riskFor(t *testing.T, classes []report.RiskClass, classID, studentID uuid.UUID) *report.RiskStudent {
	t.Helper()
	for _, class := range classes {
		if class.ClassID != classID {
			continue
		}
		for i := range class.Students {
			if class.Students[i].ID == studentID {
				return &class.Students[i]
			}
		}
	}
	return nil
}

func findClass(classes []report.RiskClass, classID uuid.UUID) *report.RiskClass {
	for i := range classes {
		if classes[i].ClassID == classID {
			return &classes[i]
		}
	}
	return nil
}

func assertLowSubjectsMatchLedger(t *testing.T, env *apptest.Env, classes []report.RiskClass, classID uuid.UUID, threshold int) {
	t.Helper()
	ledger, err := env.Grading.Ledger(context.Background(), env.Admin, classID, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range ledger.Rows {
		var want []string
		for col, score := range row.Scores {
			if score != nil && *score < float64(threshold) {
				want = append(want, ledger.Subjects[col].Code)
			}
		}
		var got []string
		if risky := riskFor(t, classes, classID, row.StudentID); risky != nil {
			got = risky.LowSubjects
		}
		if !slices.Equal(got, want) {
			t.Fatalf("low subjects for %s differ from the ledger: got %v want %v", row.FullName, got, want)
		}
	}
}

func TestReports(t *testing.T) {
	env := apptest.New(t)
	ctx := context.Background()
	school := env.School(t)
	teacher := school.Teacher(t)
	room := school.Room(t, teacher, 3)
	other := school.Room(t, school.Teacher(t), 1)
	alice, bob := room.Students[0], room.Students[1]
	env.SetSetting(t, setting.GroupRisk, setting.KeyRiskPendingAssignments, 1)

	for i := range 3 {
		meeting, err := env.Materials.Create(ctx, teacher, room.ID, material.MeetingInput{Title: "Pertemuan", Status: material.StatusPublished})
		if err != nil {
			t.Fatal(err)
		}
		if i == 0 {
			if _, err := env.Materials.Get(ctx, alice, meeting.ID); err != nil {
				t.Fatal(err)
			}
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
		env.Clock.Advance(time.Minute)
	}
	task, err := env.Assignments.Create(ctx, teacher, room.ID, assignment.Input{
		Title: "Latihan", DueAt: env.Clock.Now().Add(time.Hour), MaxScore: 100, SubmissionType: assignment.TypeText, Status: assignment.StatusPublished,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := env.Assignments.Submit(ctx, alice, task.ID, assignment.SubmitInput{IdempotencyKey: "a", Text: "jawaban"}); err != nil {
		t.Fatal(err)
	}

	board, err := env.Reports.Dashboard(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if board.Date.Format("2006-01-02") != "2026-12-07" || board.WeekStart != board.Date {
		t.Fatalf("dashboard must use the school day: %v %v", board.Date, board.WeekStart)
	}
	for _, class := range board.Attendance {
		if class.ClassID == room.ClassID && (class.Sessions != 3 || class.Present != 3 || class.Expected != 9) {
			t.Fatalf("unexpected attendance today %+v", class)
		}
	}
	if len(board.MissingMaterial) != 1 || board.MissingMaterial[0].ID != other.ID {
		t.Fatalf("only the classroom without material this week is listed: %+v", board.MissingMaterial)
	}

	if _, err := env.Reports.AttendanceRecap(ctx, teacher, report.ScopeInput{}, ""); !fault.HasCode(err, fault.CodeValidation) {
		t.Fatalf("a teacher without homeroom must pick a scope, got %v", err)
	}
	if _, err := env.Reports.AttendanceRecap(ctx, teacher, report.ScopeInput{ClassID: &room.ClassID}, ""); !fault.HasCode(err, fault.ErrNotFound.Code) {
		t.Fatalf("class reports belong to homeroom teachers, got %v", err)
	}
	if _, err := env.Reports.AttendanceRecap(ctx, teacher, report.ScopeInput{ClassroomID: &other.ID}, ""); err == nil {
		t.Fatal("teachers only see their own classrooms")
	}
	if _, err := env.Reports.AttendanceRecap(ctx, teacher, report.ScopeInput{ClassroomID: &room.ID}, "2026-13"); !fault.HasCode(err, fault.CodeValidation) {
		t.Fatalf("month must be valid, got %v", err)
	}
	recap, err := env.Reports.AttendanceRecap(ctx, teacher, report.ScopeInput{ClassroomID: &room.ID}, "")
	if err != nil {
		t.Fatal(err)
	}
	if recap.Sessions != 3 || len(recap.Rows) != 3 {
		t.Fatalf("unexpected recap %+v", recap)
	}
	for _, row := range recap.Rows {
		if row.ID == alice.UserID && (row.Present != 3 || *recap.Rate(row) != 100) {
			t.Fatalf("alice attended every session %+v", row)
		}
		if row.ID == bob.UserID && (row.Absent != 3 || *recap.Rate(row) != 0) {
			t.Fatalf("bob missed every session %+v", row)
		}
	}
	empty, err := env.Reports.AttendanceRecap(ctx, teacher, report.ScopeInput{ClassroomID: &room.ID}, "2026-11")
	if err != nil || empty.Sessions != 0 || empty.Rate(empty.Rows[0]) != nil {
		t.Fatalf("other months are empty: %v %+v", err, empty)
	}
	var buf bytes.Buffer
	if err := env.Reports.WriteAttendance(ctx, &buf, recap, report.FormatPDF); err != nil || !strings.HasPrefix(buf.String(), "%PDF") {
		t.Fatalf("attendance pdf failed: %v", err)
	}
	buf.Reset()
	if err := env.Reports.WriteAttendance(ctx, &buf, recap, report.FormatXLSX); err != nil {
		t.Fatal(err)
	}
	if rows, err := sheet.Read(buf.Bytes()); err != nil || len(rows) != 7 || !slices.ContainsFunc(rows, func(row []string) bool { return slices.Contains(row, "L/P") }) {
		t.Fatalf("attendance xlsx failed: %v %v", err, rows)
	}

	if _, err := env.Academic.SetHomeroom(ctx, env.Admin, room.ClassID, &teacher.UserID); err != nil {
		t.Fatal(err)
	}
	classRecap, err := env.Reports.AttendanceRecap(ctx, teacher, report.ScopeInput{}, "2026-12")
	if err != nil || classRecap.Scope.ClassID == nil || *classRecap.Scope.ClassID != room.ClassID || classRecap.Sessions != 3 {
		t.Fatalf("homeroom teachers default to their class: %v %+v", err, classRecap.Scope)
	}

	activity, err := env.Reports.Activity(ctx, teacher, report.ScopeInput{ClassroomID: &room.ID})
	if err != nil {
		t.Fatal(err)
	}
	if activity.Totals.Materials != 3 || activity.Totals.Assignments != 1 {
		t.Fatalf("unexpected totals %+v", activity.Totals)
	}
	for _, row := range activity.Rows {
		if row.ID == alice.UserID && (row.MaterialsOpened != 1 || row.AssignmentsSubmitted != 1) {
			t.Fatalf("unexpected activity for alice %+v", row)
		}
	}

	env.Clock.Advance(2 * time.Hour)
	if _, _, err := env.Reports.AtRisk(ctx, teacher, &other.ClassID); !fault.HasCode(err, fault.ErrNotFound.Code) {
		t.Fatalf("teachers only see at-risk students of their class, got %v", err)
	}
	limits, classes, err := env.Reports.AtRisk(ctx, env.Admin, nil)
	if err != nil {
		t.Fatal(err)
	}
	if limits.AbsentStreak != 3 || limits.Overdue != 1 || limits.Grade != 75 {
		t.Fatalf("thresholds come from settings %+v", limits)
	}
	risky := riskFor(t, classes, room.ClassID, bob.UserID)
	if risky == nil || risky.AbsentStreak != 3 || risky.Overdue != 1 || !slices.Contains(risky.Reasons, report.ReasonAbsentStreak) ||
		!slices.Contains(risky.Reasons, report.ReasonOverdue) || !slices.Contains(risky.LowSubjects, "MTK") {
		t.Fatalf("bob must be flagged %+v", risky)
	}
	if fine := riskFor(t, classes, room.ClassID, alice.UserID); fine != nil && (slices.Contains(fine.Reasons, report.ReasonAbsentStreak) || slices.Contains(fine.Reasons, report.ReasonOverdue)) {
		t.Fatalf("alice attended and submitted %+v", fine)
	}
	assertLowSubjectsMatchLedger(t, env, classes, room.ClassID, limits.Grade)
	single, single2, err := env.Reports.AtRisk(ctx, env.Admin, &room.ClassID)
	if err != nil || single != limits || len(single2) != 1 || !reflect.DeepEqual(single2[0], *findClass(classes, room.ClassID)) {
		t.Fatalf("single class report must equal the school-wide entry: %v %+v", err, single2)
	}

	if _, _, err := env.Reports.LoginCards(ctx, school.Teacher(t), &room.ClassID); !fault.HasCode(err, fault.ErrNotFound.Code) {
		t.Fatalf("login cards belong to the homeroom teacher, got %v", err)
	}
	class, cards, err := env.Reports.LoginCards(ctx, teacher, nil)
	if err != nil || len(cards) != 3 {
		t.Fatalf("unexpected login cards %v %d", err, len(cards))
	}
	for _, card := range cards {
		if card.InitialPassword == nil || *card.InitialPassword == "" {
			t.Fatalf("new students still have their initial password %+v", card)
		}
	}
	buf.Reset()
	if err := env.Reports.WriteLoginCards(ctx, &buf, class, cards); err != nil || !strings.HasPrefix(buf.String(), "%PDF") {
		t.Fatalf("login cards pdf failed: %v", err)
	}
	entity := "class"
	logs, _ := env.Audit.List(ctx, audit.Filter{Entity: &entity}, database.Page{Limit: 10})
	found := false
	for _, entry := range logs {
		found = found || entry.Action == "report.login_cards"
	}
	if !found {
		t.Fatal("printing login cards must be audited")
	}
}
