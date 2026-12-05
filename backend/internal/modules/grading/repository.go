package grading

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"

	"pjj/internal/modules/setting"
	"pjj/internal/platform/database"
	"pjj/internal/platform/database/query"
)

type Repository struct {
	db *database.DB
}

func NewRepository(db *database.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) LockedForWrite(ctx context.Context, semesterID uuid.UUID) (*time.Time, error) {
	locked, err := r.db.Q(ctx).GradesLockForWrite(ctx, semesterID)
	return locked, database.MapError(err)
}

type totalsScope struct {
	now              time.Time
	hideUnreleased   bool
	quizClosedBefore time.Time
}

func (r *Repository) Totals(ctx context.Context, classroomID uuid.UUID, scope totalsScope) (map[uuid.UUID]totals, error) {
	now := scope.now
	q := r.db.Q(ctx)
	out := map[uuid.UUID]totals{}
	assignments, err := q.AssignmentTotals(ctx, query.AssignmentTotalsParams{ClassroomID: classroomID, Now: now})
	if err != nil {
		return nil, err
	}
	for _, row := range assignments {
		t := out[row.StudentID]
		t.assignmentCount, t.assignmentSum = int(row.Counted), row.Total
		out[row.StudentID] = t
	}
	quizzes, err := q.QuizTotals(ctx, query.QuizTotalsParams{ClassroomID: classroomID, Now: now, HideUnreleased: scope.hideUnreleased, ClosedBefore: scope.quizClosedBefore})
	if err != nil {
		return nil, err
	}
	for _, row := range quizzes {
		t := out[row.StudentID]
		t.quizCount, t.quizSum = int(row.Counted), row.Total
		out[row.StudentID] = t
	}
	attendance, err := q.AttendanceTotals(ctx, classroomID)
	if err != nil {
		return nil, err
	}
	for _, row := range attendance {
		t := out[row.StudentID]
		t.sessions, t.present = int(row.Counted), int(row.Present)
		out[row.StudentID] = t
	}
	return out, nil
}

type snapshotRow struct {
	grade      StudentGrade
	computedAt time.Time
	weights    setting.Weights
	threshold  int
}

func (r *Repository) Snapshot(ctx context.Context, classroomID uuid.UUID) (map[uuid.UUID]snapshotRow, error) {
	rows, err := r.db.Q(ctx).ListFinalGrades(ctx, classroomID)
	if err != nil {
		return nil, err
	}
	out := make(map[uuid.UUID]snapshotRow, len(rows))
	for _, row := range rows {
		var weights setting.Weights
		_ = json.Unmarshal(row.Weights, &weights)
		final := 0.0
		if value := database.FloatFromNumeric(row.FinalScore); value != nil {
			final = *value
		}
		out[row.StudentID] = snapshotRow{
			grade: StudentGrade{
				StudentID: row.StudentID, AssignmentAvg: database.FloatFromNumeric(row.AssignmentAvg),
				QuizAvg: database.FloatFromNumeric(row.QuizAvg), AttendancePct: database.FloatFromNumeric(row.AttendancePct),
				FinalScore: final, Passed: row.Passed, AssignmentCount: int(row.AssignmentCount), QuizCount: int(row.QuizCount),
				AttendanceCount: int(row.AttendanceCount),
			},
			computedAt: row.ComputedAt, weights: weights, threshold: int(row.Threshold),
		}
	}
	return out, nil
}

func (r *Repository) ReplaceSnapshot(ctx context.Context, recap Recap, lockedAt time.Time) error {
	q := r.db.Q(ctx)
	if err := q.DeleteFinalGrades(ctx, recap.Classroom.ID); err != nil {
		return err
	}
	weights, err := json.Marshal(recap.Weights)
	if err != nil {
		return err
	}
	rows := make([]query.InsertFinalGradesParams, len(recap.Students))
	for i, student := range recap.Students {
		rows[i] = query.InsertFinalGradesParams{
			SemesterID: recap.Classroom.SemesterID, ClassroomID: recap.Classroom.ID, StudentID: student.StudentID,
			AssignmentAvg: database.NumericFromOptional(student.AssignmentAvg), QuizAvg: database.NumericFromOptional(student.QuizAvg),
			AttendancePct: database.NumericFromOptional(student.AttendancePct), AssignmentCount: int32(student.AssignmentCount),
			QuizCount: int32(student.QuizCount), AttendanceCount: int32(student.AttendanceCount), FinalScore: database.NumericFromFloat(student.FinalScore),
			Passed: student.Passed, Weights: weights, Threshold: int32(recap.Threshold), ComputedAt: recap.ComputedAt,
		}
	}
	if len(rows) > 0 {
		if _, err := q.InsertFinalGrades(ctx, rows); err != nil {
			return database.MapError(err)
		}
	}
	return q.MarkClassroomSnapshot(ctx, query.MarkClassroomSnapshotParams{ID: recap.Classroom.ID, GradesSnapshotAt: &lockedAt})
}

func (r *Repository) SnapshotAt(ctx context.Context, classroomID uuid.UUID) (*time.Time, error) {
	at, err := r.db.Q(ctx).ClassroomSnapshotAt(ctx, classroomID)
	return at, database.MapError(err)
}

func (r *Repository) SemesterClassrooms(ctx context.Context, semesterID uuid.UUID) ([]uuid.UUID, error) {
	return r.db.Q(ctx).ListSemesterClassroomIDs(ctx, semesterID)
}

func (r *Repository) ClassClassrooms(ctx context.Context, classID, semesterID uuid.UUID) ([]uuid.UUID, error) {
	return r.db.Q(ctx).ListClassClassroomIDs(ctx, query.ListClassClassroomIDsParams{ClassID: classID, SemesterID: semesterID})
}
