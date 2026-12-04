package material

import (
	"context"
	"time"

	"github.com/google/uuid"

	"pjj/internal/modules/upload"
	"pjj/internal/platform/database"
	"pjj/internal/platform/database/query"
)

type Repository struct {
	db *database.DB
}

func NewRepository(db *database.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) List(ctx context.Context, classroomID uuid.UUID, viewer *uuid.UUID, publishedOnly bool, now time.Time) ([]Meeting, error) {
	rows, err := r.db.Q(ctx).ListMeetings(ctx, query.ListMeetingsParams{
		ViewerID: viewer, ClassroomID: classroomID, PublishedOnly: publishedOnly, Now: now,
	})
	if err != nil {
		return nil, err
	}
	out := make([]Meeting, len(rows))
	for i, row := range rows {
		meeting := meetingFromRow(query.Meeting{
			ID: row.ID, ClassroomID: row.ClassroomID, Number: row.Number, Title: row.Title, Content: row.Content,
			YoutubeID: row.YoutubeID, Status: row.Status, PublishAt: row.PublishAt, CreatedBy: row.CreatedBy,
			CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
		})
		meeting.ViewCount, meeting.Viewed = int(row.ViewCount), row.Viewed
		out[i] = meeting
	}
	return out, nil
}

func (r *Repository) Get(ctx context.Context, id uuid.UUID) (Meeting, error) {
	row, err := r.db.Q(ctx).GetMeeting(ctx, id)
	if err != nil {
		return Meeting{}, database.MapError(err)
	}
	return meetingFromRow(row), nil
}

func (r *Repository) NextNumber(ctx context.Context, classroomID uuid.UUID) (int, error) {
	next, err := r.db.Q(ctx).NextMeetingNumber(ctx, classroomID)
	return int(next), err
}

func mapNumber(err error) error {
	if _, unique := database.UniqueConstraint(err); unique {
		return errNumberTaken
	}
	return database.MapError(err)
}

func (r *Repository) Create(ctx context.Context, params query.CreateMeetingParams) (Meeting, error) {
	row, err := r.db.Q(ctx).CreateMeeting(ctx, params)
	if err != nil {
		return Meeting{}, mapNumber(err)
	}
	return meetingFromRow(row), nil
}

func (r *Repository) Update(ctx context.Context, params query.UpdateMeetingParams) error {
	_, err := r.db.Q(ctx).UpdateMeeting(ctx, params)
	return mapNumber(err)
}

func (r *Repository) Delete(ctx context.Context, id uuid.UUID) error {
	_, err := r.db.Q(ctx).DeleteMeeting(ctx, id)
	return database.MapError(err)
}

func (r *Repository) ReplaceAttachments(ctx context.Context, meetingID uuid.UUID, files []upload.File) error {
	q := r.db.Q(ctx)
	if err := q.ClearMeetingAttachments(ctx, meetingID); err != nil {
		return err
	}
	for i, file := range files {
		if err := q.AddMeetingAttachment(ctx, query.AddMeetingAttachmentParams{MeetingID: meetingID, FileID: file.ID, Position: int32(i)}); err != nil {
			return err
		}
	}
	return nil
}

func (r *Repository) Attachments(ctx context.Context, meetingID uuid.UUID) ([]upload.File, error) {
	rows, err := r.db.Q(ctx).ListMeetingAttachments(ctx, meetingID)
	if err != nil {
		return nil, err
	}
	out := make([]upload.File, len(rows))
	for i, row := range rows {
		out[i] = upload.FromRow(row)
	}
	return out, nil
}

func (r *Repository) RecordView(ctx context.Context, meetingID, studentID uuid.UUID, at time.Time) error {
	return r.db.Q(ctx).RecordMaterialView(ctx, query.RecordMaterialViewParams{MeetingID: meetingID, StudentID: studentID, FirstViewedAt: at})
}

func (r *Repository) Views(ctx context.Context, meetingID uuid.UUID) (map[uuid.UUID]query.MaterialView, error) {
	rows, err := r.db.Q(ctx).ListMaterialViews(ctx, meetingID)
	if err != nil {
		return nil, err
	}
	out := make(map[uuid.UUID]query.MaterialView, len(rows))
	for _, row := range rows {
		out[row.StudentID] = row
	}
	return out, nil
}

func (r *Repository) MeetingsForFile(ctx context.Context, fileID uuid.UUID) ([]Meeting, error) {
	rows, err := r.db.Q(ctx).MeetingsForFile(ctx, fileID)
	if err != nil {
		return nil, err
	}
	out := make([]Meeting, len(rows))
	for i, row := range rows {
		out[i] = meetingFromRow(row)
	}
	return out, nil
}
