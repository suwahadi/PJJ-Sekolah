package grading

import (
	"time"

	"github.com/google/uuid"

	"pjj/internal/modules/classroom"
	"pjj/internal/modules/setting"
	"pjj/internal/platform/database"
	"pjj/internal/platform/fault"
)

const (
	auditEntity  = "classroom"
	auditWeights = "grading.weights_changed"
	codeReason   = "grading.reason_required"
)

var errLocked = fault.New(fault.Locked, "grading.locked")

type StudentGrade struct {
	StudentID       uuid.UUID
	FullName        string
	NISN            *string
	Gender          *string
	AssignmentAvg   *float64
	QuizAvg         *float64
	AttendancePct   *float64
	AssignmentCount int
	QuizCount       int
	AttendanceCount int
	FinalScore      float64
	Passed          bool
}

type Recap struct {
	Classroom      classroom.Classroom
	Weights        setting.Weights
	ThresholdLabel string
	Threshold      int
	LockedAt       *time.Time
	ComputedAt     time.Time
	Students       []StudentGrade
}

type LedgerSubject struct {
	ClassroomID uuid.UUID
	Code        string
	Name        string
}

type LedgerRow struct {
	StudentID uuid.UUID
	FullName  string
	NISN      *string
	Gender    *string
	Scores    []*float64
	Average   *float64
}

type Ledger struct {
	ClassID        uuid.UUID
	ClassName      string
	SemesterID     uuid.UUID
	SemesterLabel  string
	ThresholdLabel string
	Threshold      int
	LockedAt       *time.Time
	Subjects       []LedgerSubject
	Rows           []LedgerRow
}

type totals struct {
	assignmentCount int
	assignmentSum   float64
	quizCount       int
	quizSum         float64
	sessions        int
	present         int
}

func average(sum float64, count int) *float64 {
	if count == 0 {
		return nil
	}
	value := database.RoundScore(sum / float64(count))
	return &value
}

func finalScore(w setting.Weights, assignment, quiz, attendance *float64) float64 {
	sum, weight := 0.0, 0
	for _, part := range []struct {
		value  *float64
		weight int
	}{{assignment, w.Assignment}, {quiz, w.Quiz}, {attendance, w.Attendance}} {
		if part.value != nil && part.weight > 0 {
			sum += *part.value * float64(part.weight)
			weight += part.weight
		}
	}
	if weight == 0 {
		return 0
	}
	return database.RoundScore(sum / float64(weight))
}

func grade(member classroom.Member, t totals, w setting.Weights, threshold int) StudentGrade {
	out := StudentGrade{
		StudentID: member.ID, FullName: member.FullName, NISN: member.NISN, Gender: member.Gender,
		AssignmentAvg: average(t.assignmentSum, t.assignmentCount), QuizAvg: average(t.quizSum, t.quizCount),
		AttendancePct:   average(float64(t.present)*100, t.sessions),
		AssignmentCount: t.assignmentCount, QuizCount: t.quizCount, AttendanceCount: t.sessions,
	}
	out.FinalScore = finalScore(w, out.AssignmentAvg, out.QuizAvg, out.AttendancePct)
	out.Passed = out.FinalScore >= float64(threshold)
	return out
}
