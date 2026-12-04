package attendance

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

func (r *Repository) Create(ctx context.Context, meetingID, classroomID uuid.UUID, opensAt, closesAt time.Time, by uuid.UUID) (Session, error) {
	row, err := r.db.Q(ctx).CreateAttendanceSession(ctx, query.CreateAttendanceSessionParams{
		MeetingID: meetingID, ClassroomID: classroomID, OpensAt: opensAt, ClosesAt: closesAt, CreatedBy: by,
	})
	if err != nil {
		return Session{}, database.MapError(err)
	}
	return sessionFromRow(row), nil
}

func (r *Repository) Get(ctx context.Context, id uuid.UUID) (Session, error) {
	row, err := r.db.Q(ctx).GetAttendanceSession(ctx, id)
	if err != nil {
		return Session{}, database.MapError(err)
	}
	return sessionFromRow(row), nil
}

func (r *Repository) ByMeeting(ctx context.Context, meetingID uuid.UUID) (Session, error) {
	row, err := r.db.Q(ctx).GetAttendanceSessionByMeeting(ctx, meetingID)
	if err != nil {
		return Session{}, database.MapError(err)
	}
	return sessionFromRow(row), nil
}

func (r *Repository) Close(ctx context.Context, id uuid.UUID, at time.Time) error {
	_, err := r.db.Q(ctx).CloseAttendanceSession(ctx, query.CloseAttendanceSessionParams{ID: id, ClosesAt: at})
	return err
}

func (r *Repository) Due(ctx context.Context, now time.Time, limit int) ([]Session, error) {
	rows, err := r.db.Q(ctx).ListDueAttendanceSessions(ctx, query.ListDueAttendanceSessionsParams{ClosesAt: now, Limit: int32(limit)})
	if err != nil {
		return nil, err
	}
	out := make([]Session, len(rows))
	for i, row := range rows {
		out[i] = sessionFromRow(row)
	}
	return out, nil
}

func (r *Repository) MarkFinalized(ctx context.Context, id uuid.UUID, at time.Time) error {
	return r.db.Q(ctx).MarkAttendanceFinalized(ctx, query.MarkAttendanceFinalizedParams{ID: id, FinalizedAt: &at})
}

func (r *Repository) InsertIfAbsent(ctx context.Context, sessionID, studentID uuid.UUID, status, source string, at time.Time, by *uuid.UUID) (Record, bool, error) {
	row, err := r.db.Q(ctx).InsertAttendanceRecord(ctx, query.InsertAttendanceRecordParams{
		SessionID: sessionID, StudentID: studentID, Status: status, Source: source, RecordedAt: at, UpdatedBy: by,
	})
	if database.IsNotFound(err) {
		return Record{}, false, nil
	}
	if err != nil {
		return Record{}, false, database.MapError(err)
	}
	return recordFromRow(row), true, nil
}

func (r *Repository) Upsert(ctx context.Context, sessionID, studentID uuid.UUID, change Change, at time.Time, by uuid.UUID) (Record, error) {
	row, err := r.db.Q(ctx).UpsertAttendanceRecord(ctx, query.UpsertAttendanceRecordParams{
		SessionID: sessionID, StudentID: studentID, Status: change.Status, Source: SourceTeacher, Note: optional(change.Note),
		RecordedAt: at, UpdatedBy: &by,
	})
	if err != nil {
		return Record{}, database.MapError(err)
	}
	return recordFromRow(row), nil
}

func (r *Repository) Record(ctx context.Context, id uuid.UUID) (Record, error) {
	row, err := r.db.Q(ctx).GetAttendanceRecord(ctx, id)
	if err != nil {
		return Record{}, database.MapError(err)
	}
	return recordFromRow(row), nil
}

func (r *Repository) StudentRecord(ctx context.Context, sessionID, studentID uuid.UUID) (*Record, error) {
	row, err := r.db.Q(ctx).GetStudentAttendanceRecord(ctx, query.GetStudentAttendanceRecordParams{SessionID: sessionID, StudentID: studentID})
	if database.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	record := recordFromRow(row)
	return &record, nil
}

func (r *Repository) Records(ctx context.Context, sessionID uuid.UUID) (map[uuid.UUID]Record, error) {
	rows, err := r.db.Q(ctx).ListAttendanceRecords(ctx, sessionID)
	if err != nil {
		return nil, err
	}
	out := make(map[uuid.UUID]Record, len(rows))
	for _, row := range rows {
		out[row.StudentID] = recordFromRow(row)
	}
	return out, nil
}

func optional(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}
