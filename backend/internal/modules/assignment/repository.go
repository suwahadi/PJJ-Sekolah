package assignment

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

func (r *Repository) List(ctx context.Context, classroomID uuid.UUID, viewer *uuid.UUID, publishedOnly bool, now time.Time) ([]Assignment, error) {
	rows, err := r.db.Q(ctx).ListAssignments(ctx, query.ListAssignmentsParams{
		ViewerID: viewer, ClassroomID: classroomID, PublishedOnly: publishedOnly, Now: now,
	})
	if err != nil {
		return nil, err
	}
	out := make([]Assignment, len(rows))
	for i, row := range rows {
		item := fromRow(query.Assignment{
			ID: row.ID, ClassroomID: row.ClassroomID, Title: row.Title, Instructions: row.Instructions, DueAt: row.DueAt,
			MaxScore: row.MaxScore, SubmissionType: row.SubmissionType, AllowedTypes: row.AllowedTypes,
			MaxFileMb: row.MaxFileMb, MaxFiles: row.MaxFiles, AllowLate: row.AllowLate, Status: row.Status,
			PublishAt: row.PublishAt, CreatedBy: row.CreatedBy, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
		})
		item.SubmissionCount = int(row.SubmissionCount)
		item.MySubmissionID = row.MySubmissionID
		item.MySubmissionLate = row.MySubmissionLate
		item.MyScore = database.FloatFromNumeric(row.MyScore)
		out[i] = item
	}
	return out, nil
}

func (r *Repository) Get(ctx context.Context, id uuid.UUID) (Assignment, error) {
	row, err := r.db.Q(ctx).GetAssignment(ctx, id)
	if err != nil {
		return Assignment{}, database.MapError(err)
	}
	return fromRow(row), nil
}

func (r *Repository) Create(ctx context.Context, params query.CreateAssignmentParams) (Assignment, error) {
	row, err := r.db.Q(ctx).CreateAssignment(ctx, params)
	if err != nil {
		return Assignment{}, database.MapError(err)
	}
	return fromRow(row), nil
}

func (r *Repository) Update(ctx context.Context, params query.UpdateAssignmentParams) error {
	_, err := r.db.Q(ctx).UpdateAssignment(ctx, params)
	return database.MapError(err)
}

func (r *Repository) Delete(ctx context.Context, id uuid.UUID) (bool, error) {
	affected, err := r.db.Q(ctx).DeleteAssignment(ctx, id)
	if err != nil {
		return false, database.MapError(err)
	}
	return affected > 0, nil
}

func (r *Repository) ReplaceAttachments(ctx context.Context, assignmentID uuid.UUID, files []upload.File) error {
	q := r.db.Q(ctx)
	if err := q.ClearAssignmentAttachments(ctx, assignmentID); err != nil {
		return err
	}
	for i, file := range files {
		if err := q.AddAssignmentAttachment(ctx, query.AddAssignmentAttachmentParams{AssignmentID: assignmentID, FileID: file.ID, Position: int32(i)}); err != nil {
			return err
		}
	}
	return nil
}

func filesFromRows(rows []query.File) []upload.File {
	out := make([]upload.File, len(rows))
	for i, row := range rows {
		out[i] = upload.FromRow(row)
	}
	return out
}

func (r *Repository) Attachments(ctx context.Context, assignmentID uuid.UUID) ([]upload.File, error) {
	rows, err := r.db.Q(ctx).ListAssignmentAttachments(ctx, assignmentID)
	if err != nil {
		return nil, err
	}
	return filesFromRows(rows), nil
}

func (r *Repository) ForFile(ctx context.Context, fileID uuid.UUID) ([]Assignment, error) {
	rows, err := r.db.Q(ctx).AssignmentsForFile(ctx, fileID)
	if err != nil {
		return nil, err
	}
	out := make([]Assignment, len(rows))
	for i, row := range rows {
		out[i] = fromRow(row)
	}
	return out, nil
}

func (r *Repository) ByIdempotencyKey(ctx context.Context, studentID uuid.UUID, key string) (*Submission, error) {
	row, err := r.db.Q(ctx).GetSubmissionByIdempotencyKey(ctx, query.GetSubmissionByIdempotencyKeyParams{StudentID: studentID, IdempotencyKey: key})
	return optionalSubmission(row, err)
}

func (r *Repository) Current(ctx context.Context, assignmentID, studentID uuid.UUID) (*Submission, error) {
	row, err := r.db.Q(ctx).GetCurrentSubmission(ctx, query.GetCurrentSubmissionParams{AssignmentID: assignmentID, StudentID: studentID})
	return optionalSubmission(row, err)
}

func optionalSubmission(row query.Submission, err error) (*Submission, error) {
	if database.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	submission := submissionFromRow(row)
	return &submission, nil
}

func (r *Repository) Retire(ctx context.Context, assignmentID, studentID uuid.UUID) (bool, error) {
	affected, err := r.db.Q(ctx).RetireCurrentSubmission(ctx, query.RetireCurrentSubmissionParams{AssignmentID: assignmentID, StudentID: studentID})
	return affected > 0, err
}

func (r *Repository) LockSlot(ctx context.Context, assignmentID, studentID uuid.UUID) error {
	return r.db.Q(ctx).LockSubmissionSlot(ctx, query.LockSubmissionSlotParams{AssignmentID: assignmentID, StudentID: studentID})
}

func (r *Repository) CreateSubmission(ctx context.Context, params query.CreateSubmissionParams, files []upload.File) (Submission, error) {
	q := r.db.Q(ctx)
	row, err := q.CreateSubmission(ctx, params)
	if err != nil {
		return Submission{}, database.MapError(err)
	}
	for i, file := range files {
		if err := q.AddSubmissionFile(ctx, query.AddSubmissionFileParams{SubmissionID: row.ID, FileID: file.ID, Sha256: file.SHA256, Position: int32(i)}); err != nil {
			return Submission{}, err
		}
	}
	submission := submissionFromRow(row)
	submission.Files = files
	return submission, nil
}

func (r *Repository) Submission(ctx context.Context, id uuid.UUID) (Submission, error) {
	row, err := r.db.Q(ctx).GetSubmission(ctx, id)
	if err != nil {
		return Submission{}, database.MapError(err)
	}
	return submissionFromRow(row), nil
}

func (r *Repository) SubmissionFiles(ctx context.Context, submissionID uuid.UUID) ([]upload.File, error) {
	rows, err := r.db.Q(ctx).ListSubmissionFiles(ctx, submissionID)
	if err != nil {
		return nil, err
	}
	return filesFromRows(rows), nil
}

func (r *Repository) History(ctx context.Context, assignmentID, studentID uuid.UUID) ([]Submission, error) {
	rows, err := r.db.Q(ctx).ListStudentSubmissions(ctx, query.ListStudentSubmissionsParams{AssignmentID: assignmentID, StudentID: studentID})
	if err != nil {
		return nil, err
	}
	out := make([]Submission, len(rows))
	for i, row := range rows {
		out[i] = submissionFromRow(row)
	}
	return out, nil
}

func (r *Repository) CurrentSubmissions(ctx context.Context, assignmentID uuid.UUID) (map[uuid.UUID]Submission, error) {
	rows, err := r.db.Q(ctx).ListCurrentSubmissions(ctx, assignmentID)
	if err != nil {
		return nil, err
	}
	out := make(map[uuid.UUID]Submission, len(rows))
	for _, row := range rows {
		out[row.StudentID] = submissionFromRow(row)
	}
	return out, nil
}

func (r *Repository) Grade(ctx context.Context, id uuid.UUID, in GradeInput, at time.Time, by uuid.UUID) (Submission, error) {
	var feedback *string
	if in.Feedback != "" {
		feedback = &in.Feedback
	}
	row, err := r.db.Q(ctx).GradeSubmission(ctx, query.GradeSubmissionParams{
		ID: id, Score: database.NumericFromFloat(in.Score), Feedback: feedback, GradedAt: &at, GradedBy: &by,
	})
	if database.IsNotFound(err) {
		return Submission{}, errNotCurrent
	}
	if err != nil {
		return Submission{}, err
	}
	return submissionFromRow(row), nil
}

func (r *Repository) Duplicates(ctx context.Context, assignmentID uuid.UUID) ([]Duplicate, error) {
	rows, err := r.db.Q(ctx).ListDuplicateFiles(ctx, assignmentID)
	if err != nil {
		return nil, err
	}
	var out []Duplicate
	for _, row := range rows {
		entry := DuplicateEntry{SubmissionID: row.SubmissionID, StudentID: row.StudentID, FileID: row.FileID, FileName: row.OriginalName}
		if n := len(out); n > 0 && out[n-1].SHA256 == row.Sha256 {
			out[n-1].Entries = append(out[n-1].Entries, entry)
			continue
		}
		out = append(out, Duplicate{SHA256: row.Sha256, Entries: []DuplicateEntry{entry}})
	}
	return out, nil
}

func (r *Repository) SubmissionsForFile(ctx context.Context, fileID uuid.UUID) ([]Submission, error) {
	rows, err := r.db.Q(ctx).SubmissionsForFile(ctx, fileID)
	if err != nil {
		return nil, err
	}
	out := make([]Submission, len(rows))
	for i, row := range rows {
		out[i] = submissionFromRow(row)
	}
	return out, nil
}

func (r *Repository) DeleteExpiredFiles(ctx context.Context, endedBefore time.Time, batch int32) (int64, error) {
	return r.db.Q(ctx).DeleteExpiredSubmissionFiles(ctx, query.DeleteExpiredSubmissionFilesParams{EndedBefore: endedBefore, Batch: batch})
}
