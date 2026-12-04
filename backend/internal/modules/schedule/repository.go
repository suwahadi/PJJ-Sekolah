package schedule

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

func (r *Repository) ForClassroom(ctx context.Context, classroomID uuid.UUID) ([]Schedule, error) {
	rows, err := r.db.Q(ctx).ListClassroomSchedules(ctx, classroomID)
	if err != nil {
		return nil, err
	}
	out := make([]Schedule, len(rows))
	for i, row := range rows {
		out[i] = fromRow(row)
	}
	return out, nil
}

func (r *Repository) Get(ctx context.Context, id uuid.UUID) (Schedule, error) {
	row, err := r.db.Q(ctx).GetSchedule(ctx, id)
	if err != nil {
		return Schedule{}, database.MapError(err)
	}
	return fromRow(row), nil
}

func (r *Repository) Lock(ctx context.Context, semesterID uuid.UUID) error {
	return r.db.Q(ctx).LockSemesterSchedules(ctx, semesterID)
}

func (r *Repository) Conflict(ctx context.Context, classroomID uuid.UUID, weekday int, start, end Clock, exclude *uuid.UUID) error {
	row, err := r.db.Q(ctx).FindScheduleConflict(ctx, query.FindScheduleConflictParams{
		ClassroomID: classroomID, Weekday: int16(weekday), EndTime: end.pg(), StartTime: start.pg(), ExcludeID: exclude,
	})
	if database.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}
	if row.SameTeacher {
		return errTeacherConflict
	}
	return errClassConflict
}

func (r *Repository) Create(ctx context.Context, classroomID uuid.UUID, weekday int, start, end Clock, meetingURL *string) (Schedule, error) {
	row, err := r.db.Q(ctx).CreateSchedule(ctx, query.CreateScheduleParams{
		ClassroomID: classroomID, Weekday: int16(weekday), StartTime: start.pg(), EndTime: end.pg(), MeetingUrl: meetingURL,
	})
	if err != nil {
		return Schedule{}, database.MapError(err)
	}
	return fromRow(row), nil
}

func (r *Repository) Update(ctx context.Context, id uuid.UUID, weekday int, start, end Clock, meetingURL *string, at time.Time) (Schedule, error) {
	row, err := r.db.Q(ctx).UpdateSchedule(ctx, query.UpdateScheduleParams{
		ID: id, Weekday: int16(weekday), StartTime: start.pg(), EndTime: end.pg(), MeetingUrl: meetingURL, UpdatedAt: at,
	})
	if err != nil {
		return Schedule{}, database.MapError(err)
	}
	return fromRow(row), nil
}

func (r *Repository) Delete(ctx context.Context, id uuid.UUID) error {
	_, err := r.db.Q(ctx).DeleteSchedule(ctx, id)
	return database.MapError(err)
}

type dayRow struct {
	schedule    query.Schedule
	className   string
	subjectName string
	teacherName string
}

func (r *Repository) ForTeacherDay(ctx context.Context, semesterID, teacherID uuid.UUID, weekday int) ([]dayRow, error) {
	rows, err := r.db.Q(ctx).ListTeacherSchedulesForDay(ctx, query.ListTeacherSchedulesForDayParams{
		SemesterID: semesterID, TeacherID: teacherID, Weekday: int16(weekday),
	})
	if err != nil {
		return nil, err
	}
	out := make([]dayRow, len(rows))
	for i, row := range rows {
		out[i] = dayRow{
			schedule:  query.Schedule{ID: row.ID, ClassroomID: row.ClassroomID, Weekday: row.Weekday, StartTime: row.StartTime, EndTime: row.EndTime, MeetingUrl: row.MeetingUrl},
			className: row.ClassName, subjectName: row.SubjectName, teacherName: row.TeacherName,
		}
	}
	return out, nil
}

func (r *Repository) ForStudentDay(ctx context.Context, semesterID, studentID uuid.UUID, weekday int) ([]dayRow, error) {
	rows, err := r.db.Q(ctx).ListStudentSchedulesForDay(ctx, query.ListStudentSchedulesForDayParams{
		SemesterID: semesterID, StudentID: studentID, Weekday: int16(weekday),
	})
	if err != nil {
		return nil, err
	}
	out := make([]dayRow, len(rows))
	for i, row := range rows {
		out[i] = dayRow{
			schedule:  query.Schedule{ID: row.ID, ClassroomID: row.ClassroomID, Weekday: row.Weekday, StartTime: row.StartTime, EndTime: row.EndTime, MeetingUrl: row.MeetingUrl},
			className: row.ClassName, subjectName: row.SubjectName, teacherName: row.TeacherName,
		}
	}
	return out, nil
}
