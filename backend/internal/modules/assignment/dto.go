package assignment

import (
	"time"

	"github.com/google/uuid"

	"pjj/internal/modules/upload"
)

type assignmentRequest struct {
	Title          string      `json:"title"`
	Instructions   string      `json:"instructions"`
	DueAt          time.Time   `json:"due_at"`
	MaxScore       int         `json:"max_score"`
	SubmissionType string      `json:"submission_type"`
	AllowedTypes   []string    `json:"allowed_types"`
	MaxFileMB      *int        `json:"max_file_mb"`
	MaxFiles       *int        `json:"max_files"`
	AllowLate      bool        `json:"allow_late"`
	Status         string      `json:"status"`
	PublishAt      *time.Time  `json:"publish_at"`
	AttachmentIDs  []uuid.UUID `json:"attachment_ids"`
}

type submitRequest struct {
	Text    string      `json:"text"`
	FileIDs []uuid.UUID `json:"file_ids"`
}

type gradeRequest struct {
	Score    float64 `json:"score"`
	Feedback string  `json:"feedback"`
}

type mySubmissionResponse struct {
	ID     uuid.UUID `json:"id"`
	IsLate bool      `json:"is_late"`
	Score  *float64  `json:"score"`
}

type assignmentResponse struct {
	ID              uuid.UUID             `json:"id"`
	ClassroomID     uuid.UUID             `json:"classroom_id"`
	Title           string                `json:"title"`
	Instructions    *string               `json:"instructions,omitempty"`
	DueAt           time.Time             `json:"due_at"`
	MaxScore        int                   `json:"max_score"`
	SubmissionType  string                `json:"submission_type"`
	AllowedTypes    []string              `json:"allowed_types"`
	MaxFileMB       int                   `json:"max_file_mb"`
	MaxFiles        int                   `json:"max_files"`
	AllowLate       bool                  `json:"allow_late"`
	Status          string                `json:"status"`
	State           string                `json:"state"`
	PublishAt       *time.Time            `json:"publish_at"`
	CreatedAt       time.Time             `json:"created_at"`
	UpdatedAt       time.Time             `json:"updated_at"`
	SubmissionCount *int                  `json:"submission_count,omitempty"`
	MySubmission    *mySubmissionResponse `json:"my_submission,omitempty"`
	Attachments     []upload.FileResponse `json:"attachments,omitempty"`
}

type submissionResponse struct {
	ID           uuid.UUID             `json:"id"`
	AssignmentID uuid.UUID             `json:"assignment_id"`
	StudentID    uuid.UUID             `json:"student_id"`
	Version      int                   `json:"version"`
	Text         *string               `json:"text"`
	IsCurrent    bool                  `json:"is_current"`
	IsLate       bool                  `json:"is_late"`
	SubmittedAt  time.Time             `json:"submitted_at"`
	Score        *float64              `json:"score"`
	Feedback     *string               `json:"feedback"`
	GradedAt     *time.Time            `json:"graded_at"`
	Files        []upload.FileResponse `json:"files,omitempty"`
}

type gradeResponse struct {
	Submission       submissionResponse `json:"submission"`
	NextSubmissionID *uuid.UUID         `json:"next_submission_id"`
}

type rosterResponse struct {
	StudentID   uuid.UUID           `json:"student_id"`
	StudentName string              `json:"student_name"`
	Submission  *submissionResponse `json:"submission"`
}

type duplicateEntryResponse struct {
	SubmissionID uuid.UUID `json:"submission_id"`
	StudentID    uuid.UUID `json:"student_id"`
	FileID       uuid.UUID `json:"file_id"`
	FileName     string    `json:"file_name"`
}

type duplicateResponse struct {
	SHA256  string                   `json:"sha256"`
	Entries []duplicateEntryResponse `json:"entries"`
}

func (r assignmentRequest) input() Input {
	return Input(r)
}

func toAssignment(a Assignment, now time.Time, manager, detailed bool) assignmentResponse {
	out := assignmentResponse{
		ID: a.ID, ClassroomID: a.ClassroomID, Title: a.Title, DueAt: a.DueAt, MaxScore: a.MaxScore,
		SubmissionType: a.SubmissionType, AllowedTypes: a.AllowedTypes, MaxFileMB: a.MaxFileMB, MaxFiles: a.MaxFiles,
		AllowLate: a.AllowLate, Status: a.Status, State: a.State(now), PublishAt: a.PublishAt, CreatedAt: a.CreatedAt,
		UpdatedAt: a.UpdatedAt,
	}
	if out.AllowedTypes == nil {
		out.AllowedTypes = []string{}
	}
	if manager {
		count := a.SubmissionCount
		out.SubmissionCount = &count
	}
	if a.MySubmissionID != nil {
		out.MySubmission = &mySubmissionResponse{ID: *a.MySubmissionID, IsLate: a.MySubmissionLate != nil && *a.MySubmissionLate, Score: a.MyScore}
	}
	if detailed {
		instructions := a.Instructions
		out.Instructions = &instructions
		out.Attachments = upload.ToResponses(a.Attachments)
	}
	return out
}

func toSubmission(s Submission) submissionResponse {
	return submissionResponse{
		ID: s.ID, AssignmentID: s.AssignmentID, StudentID: s.StudentID, Version: s.Version, Text: s.TextBody,
		IsCurrent: s.IsCurrent, IsLate: s.IsLate, SubmittedAt: s.SubmittedAt, Score: s.Score, Feedback: s.Feedback,
		GradedAt: s.GradedAt, Files: upload.ToResponses(s.Files),
	}
}

func toRoster(entries []RosterEntry) []rosterResponse {
	out := make([]rosterResponse, len(entries))
	for i, entry := range entries {
		out[i] = rosterResponse{StudentID: entry.StudentID, StudentName: entry.StudentName}
		if entry.Submission != nil {
			submission := toSubmission(*entry.Submission)
			submission.Text, submission.Files = nil, nil
			out[i].Submission = &submission
		}
	}
	return out
}

func toDuplicates(items []Duplicate) []duplicateResponse {
	out := make([]duplicateResponse, len(items))
	for i, item := range items {
		entries := make([]duplicateEntryResponse, len(item.Entries))
		for j, entry := range item.Entries {
			entries[j] = duplicateEntryResponse(entry)
		}
		out[i] = duplicateResponse{SHA256: item.SHA256, Entries: entries}
	}
	return out
}
