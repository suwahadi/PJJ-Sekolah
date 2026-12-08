package report

import (
	"time"

	"github.com/google/uuid"
)

const (
	FormatJSON = "json"
	FormatXLSX = "xlsx"
	FormatPDF  = "pdf"

	ReasonAbsentStreak = "absent_streak"
	ReasonOverdue      = "overdue_assignments"
	ReasonLowGrades    = "low_grades"

	labelPrefix = "report.export."
	monthLayout = "2006-01"
)

type ScopeInput struct {
	ClassID     *uuid.UUID
	ClassroomID *uuid.UUID
}

type Student struct {
	ID          uuid.UUID
	FullName    string
	NISN        *string
	Gender      *string
	LastLoginAt *time.Time
}

type Scope struct {
	ClassID      *uuid.UUID
	ClassroomID  *uuid.UUID
	ClassName    string
	SubjectName  string
	ClassroomIDs []uuid.UUID
	Students     []Student
}

type ClassAttendance struct {
	ClassID   uuid.UUID
	ClassName string
	Sessions  int
	Present   int
	Expected  int
}

func (c ClassAttendance) Rate() *float64 {
	if c.Expected == 0 {
		return nil
	}
	rate := float64(c.Present) * 100 / float64(c.Expected)
	return &rate
}

type ClassroomRef struct {
	ID          uuid.UUID
	ClassName   string
	SubjectName string
	TeacherName string
}

type Dashboard struct {
	Date            time.Time
	WeekStart       time.Time
	Attendance      []ClassAttendance
	MissingMaterial []ClassroomRef
	ActiveQuizzes   int
	RunningAttempts int
}

type AttendanceRow struct {
	Student
	Present int
	Excused int
	Sick    int
	Absent  int
}

type AttendanceRecap struct {
	Scope    Scope
	Month    time.Time
	Sessions int
	Rows     []AttendanceRow
}

func (r AttendanceRecap) Rate(row AttendanceRow) *float64 {
	if r.Sessions == 0 {
		return nil
	}
	rate := float64(row.Present) * 100 / float64(r.Sessions)
	return &rate
}

type ActivityTotals struct {
	Materials   int
	Assignments int
	Quizzes     int
}

type ActivityRow struct {
	Student
	MaterialsOpened      int
	AssignmentsSubmitted int
	QuizzesTaken         int
}

type Activity struct {
	Scope  Scope
	Totals ActivityTotals
	Rows   []ActivityRow
}

type RiskStudent struct {
	Student
	AbsentStreak int
	Overdue      int
	LowSubjects  []string
	Reasons      []string
}

type RiskClass struct {
	ClassID   uuid.UUID
	ClassName string
	Students  []RiskStudent
}

type Thresholds struct {
	AbsentStreak int
	Overdue      int
	Grade        int
}
