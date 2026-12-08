package grading

import (
	"time"

	"github.com/google/uuid"

	"pjj/internal/modules/academic"
	"pjj/internal/modules/setting"
)

type reasonRequest struct {
	Reason string `json:"reason"`
}

type studentGradeResponse struct {
	StudentID       uuid.UUID `json:"student_id"`
	FullName        string    `json:"full_name"`
	NISN            *string   `json:"nisn"`
	Gender          *string   `json:"gender"`
	AssignmentAvg   *float64  `json:"assignment_avg"`
	QuizAvg         *float64  `json:"quiz_avg"`
	AttendancePct   *float64  `json:"attendance_pct"`
	AssignmentCount int       `json:"assignment_count"`
	QuizCount       int       `json:"quiz_count"`
	AttendanceCount int       `json:"attendance_count"`
	FinalScore      float64   `json:"final_score"`
	Passed          bool      `json:"passed"`
}

type recapResponse struct {
	ClassroomID    uuid.UUID              `json:"classroom_id"`
	Weights        setting.Weights        `json:"weights"`
	ThresholdLabel string                 `json:"threshold_label"`
	Threshold      int                    `json:"threshold"`
	LockedAt       *time.Time             `json:"locked_at"`
	ComputedAt     time.Time              `json:"computed_at"`
	Students       []studentGradeResponse `json:"students"`
}

type ledgerSubjectResponse struct {
	ClassroomID uuid.UUID `json:"classroom_id"`
	Code        string    `json:"code"`
	Name        string    `json:"name"`
}

type ledgerRowResponse struct {
	StudentID uuid.UUID  `json:"student_id"`
	FullName  string     `json:"full_name"`
	NISN      *string    `json:"nisn"`
	Gender    *string    `json:"gender"`
	Scores    []*float64 `json:"scores"`
	Average   *float64   `json:"average"`
}

type ledgerResponse struct {
	ClassID        uuid.UUID               `json:"class_id"`
	ClassName      string                  `json:"class_name"`
	SemesterID     uuid.UUID               `json:"semester_id"`
	ThresholdLabel string                  `json:"threshold_label"`
	Threshold      int                     `json:"threshold"`
	LockedAt       *time.Time              `json:"locked_at"`
	Subjects       []ledgerSubjectResponse `json:"subjects"`
	Rows           []ledgerRowResponse     `json:"rows"`
}

type semesterResponse struct {
	ID               uuid.UUID  `json:"id"`
	AcademicYearID   uuid.UUID  `json:"academic_year_id"`
	AcademicYearName string     `json:"academic_year_name"`
	Term             int        `json:"term"`
	StartsOn         string     `json:"starts_on"`
	EndsOn           string     `json:"ends_on"`
	IsActive         bool       `json:"is_active"`
	GradesLockedAt   *time.Time `json:"grades_locked_at"`
	SnapshotPending  int        `json:"snapshot_pending"`
}

func toRecap(r Recap) recapResponse {
	out := recapResponse{
		ClassroomID: r.Classroom.ID, Weights: r.Weights, ThresholdLabel: r.ThresholdLabel, Threshold: r.Threshold,
		LockedAt: r.LockedAt, ComputedAt: r.ComputedAt, Students: make([]studentGradeResponse, len(r.Students)),
	}
	for i, student := range r.Students {
		out.Students[i] = studentGradeResponse(student)
	}
	return out
}

func toLedger(l Ledger) ledgerResponse {
	out := ledgerResponse{
		ClassID: l.ClassID, ClassName: l.ClassName, SemesterID: l.SemesterID, ThresholdLabel: l.ThresholdLabel,
		Threshold: l.Threshold, LockedAt: l.LockedAt, Subjects: make([]ledgerSubjectResponse, len(l.Subjects)),
		Rows: make([]ledgerRowResponse, len(l.Rows)),
	}
	for i, subject := range l.Subjects {
		out.Subjects[i] = ledgerSubjectResponse(subject)
	}
	for i, row := range l.Rows {
		out.Rows[i] = ledgerRowResponse(row)
	}
	return out
}

func toSemester(s academic.Semester) semesterResponse {
	return semesterResponse{
		ID: s.ID, AcademicYearID: s.AcademicYearID, AcademicYearName: s.AcademicYearName, Term: s.Term,
		StartsOn: s.StartsOn.Format(time.DateOnly), EndsOn: s.EndsOn.Format(time.DateOnly), IsActive: s.IsActive,
		GradesLockedAt: s.GradesLockedAt, SnapshotPending: s.SnapshotPending,
	}
}
