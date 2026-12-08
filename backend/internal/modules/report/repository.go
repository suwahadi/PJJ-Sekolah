package report

import (
	"context"
	"time"

	"github.com/google/uuid"

	"pjj/internal/platform/database"
	"pjj/internal/platform/database/query"
)

type Repository struct {
	db *database.DB
}

func NewRepository(db *database.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) ClassRoster(ctx context.Context, classID uuid.UUID) ([]Student, error) {
	rows, err := r.db.Q(ctx).ClassRoster(ctx, classID)
	if err != nil {
		return nil, err
	}
	out := make([]Student, len(rows))
	for i, row := range rows {
		out[i] = Student{ID: row.ID, FullName: row.FullName, NISN: row.Nisn, Gender: row.Gender, LastLoginAt: row.LastLoginAt}
	}
	return out, nil
}

func (r *Repository) Students(ctx context.Context, ids []uuid.UUID) ([]Student, error) {
	rows, err := r.db.Q(ctx).StudentsByID(ctx, ids)
	if err != nil {
		return nil, err
	}
	out := make([]Student, len(rows))
	for i, row := range rows {
		out[i] = Student{ID: row.ID, FullName: row.FullName, NISN: row.Nisn, Gender: row.Gender, LastLoginAt: row.LastLoginAt}
	}
	return out, nil
}

func (r *Repository) Attendance(ctx context.Context, semesterID uuid.UUID, start, end time.Time) ([]ClassAttendance, error) {
	rows, err := r.db.Q(ctx).DashboardAttendance(ctx, query.DashboardAttendanceParams{SemesterID: semesterID, DayStart: start, DayEnd: end})
	if err != nil {
		return nil, err
	}
	out := make([]ClassAttendance, len(rows))
	for i, row := range rows {
		out[i] = ClassAttendance{
			ClassID: row.ClassID, ClassName: row.ClassName, Sessions: int(row.Sessions), Present: int(row.Present),
			Expected: int(row.Sessions * row.Students),
		}
	}
	return out, nil
}

func (r *Repository) MissingMaterial(ctx context.Context, semesterID uuid.UUID, since, now time.Time) ([]ClassroomRef, error) {
	rows, err := r.db.Q(ctx).ClassroomsWithoutMaterial(ctx, query.ClassroomsWithoutMaterialParams{SemesterID: semesterID, Since: &since, Now: &now})
	if err != nil {
		return nil, err
	}
	out := make([]ClassroomRef, len(rows))
	for i, row := range rows {
		out[i] = ClassroomRef(row)
	}
	return out, nil
}

func (r *Repository) QuizStats(ctx context.Context, semesterID uuid.UUID, now time.Time) (int, int, error) {
	row, err := r.db.Q(ctx).ActiveQuizStats(ctx, query.ActiveQuizStatsParams{SemesterID: semesterID, Now: now})
	return int(row.Quizzes), int(row.AttemptsRunning), err
}

func (r *Repository) AttendanceCounts(ctx context.Context, classrooms []uuid.UUID, start, end time.Time) (map[uuid.UUID]query.AttendanceCountsRow, int, error) {
	q := r.db.Q(ctx)
	rows, err := q.AttendanceCounts(ctx, query.AttendanceCountsParams{ClassroomIds: classrooms, RangeStart: start, RangeEnd: end})
	if err != nil {
		return nil, 0, err
	}
	sessions, err := q.CountSessions(ctx, query.CountSessionsParams{ClassroomIds: classrooms, RangeStart: start, RangeEnd: end})
	if err != nil {
		return nil, 0, err
	}
	out := make(map[uuid.UUID]query.AttendanceCountsRow, len(rows))
	for _, row := range rows {
		out[row.StudentID] = row
	}
	return out, int(sessions), nil
}

func (r *Repository) ActivityTotals(ctx context.Context, classrooms []uuid.UUID, now time.Time) (ActivityTotals, error) {
	row, err := r.db.Q(ctx).ActivityTotals(ctx, query.ActivityTotalsParams{ClassroomIds: classrooms, Now: &now})
	return ActivityTotals{Materials: int(row.Materials), Assignments: int(row.Assignments), Quizzes: int(row.Quizzes)}, err
}

func (r *Repository) Activity(ctx context.Context, classrooms, students []uuid.UUID) (map[uuid.UUID]query.StudentActivityRow, error) {
	rows, err := r.db.Q(ctx).StudentActivity(ctx, query.StudentActivityParams{ClassroomIds: classrooms, StudentIds: students})
	if err != nil {
		return nil, err
	}
	out := make(map[uuid.UUID]query.StudentActivityRow, len(rows))
	for _, row := range rows {
		out[row.StudentID] = row
	}
	return out, nil
}

func (r *Repository) ClassRosters(ctx context.Context, classIDs []uuid.UUID) (map[uuid.UUID][]Student, error) {
	rows, err := r.db.Q(ctx).ClassRosters(ctx, classIDs)
	if err != nil {
		return nil, err
	}
	out := map[uuid.UUID][]Student{}
	for _, row := range rows {
		out[row.ClassID] = append(out[row.ClassID], Student{ID: row.ID, FullName: row.FullName, NISN: row.Nisn, Gender: row.Gender, LastLoginAt: row.LastLoginAt})
	}
	return out, nil
}

func (r *Repository) SemesterAbsentStreaks(ctx context.Context, semesterID uuid.UUID, classIDs []uuid.UUID) (map[uuid.UUID]int, error) {
	rows, err := r.db.Q(ctx).SemesterFinalizedAttendance(ctx, query.SemesterFinalizedAttendanceParams{SemesterID: semesterID, ClassIds: classIDs})
	if err != nil {
		return nil, err
	}
	streaks := map[uuid.UUID]int{}
	broken := map[uuid.UUID]bool{}
	for _, row := range rows {
		if broken[row.StudentID] {
			continue
		}
		if row.Status == "absent" {
			streaks[row.StudentID]++
			continue
		}
		broken[row.StudentID] = true
	}
	return streaks, nil
}

func (r *Repository) SemesterOverdue(ctx context.Context, semesterID uuid.UUID, classIDs []uuid.UUID, now time.Time) (map[uuid.UUID]int, error) {
	rows, err := r.db.Q(ctx).SemesterOverdueAssignments(ctx, query.SemesterOverdueAssignmentsParams{Now: &now, SemesterID: semesterID, ClassIds: classIDs})
	if err != nil {
		return nil, err
	}
	out := make(map[uuid.UUID]int, len(rows))
	for _, row := range rows {
		out[row.StudentID] = int(row.Overdue)
	}
	return out, nil
}
