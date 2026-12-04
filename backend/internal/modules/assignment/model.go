package assignment

import (
	"math"
	"math/big"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"pjj/internal/modules/upload"
	"pjj/internal/platform/database/query"
	"pjj/internal/platform/fault"
)

const (
	StatusDraft     = "draft"
	StatusPublished = "published"
	stateScheduled  = "scheduled"

	TypeFile = "file"
	TypeText = "text"
	TypeBoth = "both"

	codeStatus         = "assignment.status_invalid"
	codeSubmissionType = "assignment.submission_type_invalid"
	codeAllowedType    = "assignment.allowed_type_invalid"
	codeFileType       = "assignment.file_type_not_allowed"
	codeFileSize       = "assignment.file_too_large"
	auditEntity        = "submission"
	auditGrade         = "submission.graded"
	scoreScale         = 100
)

var (
	errHasSubmissions = fault.New(fault.Conflict, "assignment.has_submissions")
	errClosed         = fault.New(fault.Conflict, "assignment.closed")
	errAlreadyGraded  = fault.New(fault.Conflict, "assignment.already_graded")
	errNotCurrent     = fault.New(fault.Conflict, "assignment.submission_not_current")
	errKeyReused      = fault.New(fault.Conflict, "assignment.idempotency_key_reused")
)

type Assignment struct {
	ID               uuid.UUID
	ClassroomID      uuid.UUID
	Title            string
	Instructions     string
	DueAt            time.Time
	MaxScore         int
	SubmissionType   string
	AllowedTypes     []string
	MaxFileMB        int
	MaxFiles         int
	AllowLate        bool
	Status           string
	PublishAt        *time.Time
	CreatedAt        time.Time
	UpdatedAt        time.Time
	SubmissionCount  int
	MySubmissionID   *uuid.UUID
	MySubmissionLate *bool
	MyScore          *float64
	Attachments      []upload.File
}

func (a Assignment) State(now time.Time) string {
	if a.Status == StatusPublished && a.PublishAt != nil && a.PublishAt.After(now) {
		return stateScheduled
	}
	return a.Status
}

func (a Assignment) VisibleAt(now time.Time) bool {
	return a.Status == StatusPublished && a.PublishAt != nil && !a.PublishAt.After(now)
}

func (a Assignment) acceptsText() bool {
	return a.SubmissionType == TypeText || a.SubmissionType == TypeBoth
}

func (a Assignment) acceptsFiles() bool {
	return a.SubmissionType == TypeFile || a.SubmissionType == TypeBoth
}

type Input struct {
	Title          string
	Instructions   string
	DueAt          time.Time
	MaxScore       int
	SubmissionType string
	AllowedTypes   []string
	MaxFileMB      *int
	MaxFiles       *int
	AllowLate      bool
	Status         string
	PublishAt      *time.Time
	AttachmentIDs  []uuid.UUID
}

type Submission struct {
	ID           uuid.UUID
	AssignmentID uuid.UUID
	StudentID    uuid.UUID
	Version      int
	TextBody     *string
	IsCurrent    bool
	IsLate       bool
	SubmittedAt  time.Time
	Score        *float64
	Feedback     *string
	GradedAt     *time.Time
	Files        []upload.File
}

type SubmitInput struct {
	IdempotencyKey string
	Text           string
	FileIDs        []uuid.UUID
}

type GradeInput struct {
	Score    float64
	Feedback string
}

type GradeResult struct {
	Submission       Submission
	NextSubmissionID *uuid.UUID
}

type RosterEntry struct {
	StudentID   uuid.UUID
	StudentName string
	Submission  *Submission
}

type Duplicate struct {
	SHA256  string
	Entries []DuplicateEntry
}

type DuplicateEntry struct {
	SubmissionID uuid.UUID
	StudentID    uuid.UUID
	FileID       uuid.UUID
	FileName     string
}

func fromRow(row query.Assignment) Assignment {
	return Assignment{
		ID: row.ID, ClassroomID: row.ClassroomID, Title: row.Title, Instructions: row.Instructions, DueAt: row.DueAt,
		MaxScore: int(row.MaxScore), SubmissionType: row.SubmissionType, AllowedTypes: row.AllowedTypes,
		MaxFileMB: int(row.MaxFileMb), MaxFiles: int(row.MaxFiles), AllowLate: row.AllowLate, Status: row.Status,
		PublishAt: row.PublishAt, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
	}
}

func submissionFromRow(row query.Submission) Submission {
	return Submission{
		ID: row.ID, AssignmentID: row.AssignmentID, StudentID: row.StudentID, Version: int(row.Version),
		TextBody: row.TextBody, IsCurrent: row.IsCurrent, IsLate: row.IsLate, SubmittedAt: row.SubmittedAt,
		Score: fromNumeric(row.Score), Feedback: row.Feedback, GradedAt: row.GradedAt,
	}
}

func fromNumeric(n pgtype.Numeric) *float64 {
	if !n.Valid {
		return nil
	}
	value, err := n.Float64Value()
	if err != nil || !value.Valid {
		return nil
	}
	return &value.Float64
}

func toNumeric(value float64) pgtype.Numeric {
	return pgtype.Numeric{Int: big.NewInt(int64(math.Round(value * scoreScale))), Exp: -2, Valid: true}
}
