package user

import (
	"time"

	"github.com/google/uuid"

	"pjj/internal/platform/access"
	"pjj/internal/platform/config"
	"pjj/internal/platform/i18n"
)

const importSampleSize = 20

type teacherRequest struct {
	NIP      string `json:"nip"`
	FullName string `json:"full_name"`
	Gender   string `json:"gender"`
	Email    string `json:"email"`
	Phone    string `json:"phone"`
}

type studentRequest struct {
	NISN     string     `json:"nisn"`
	FullName string     `json:"full_name"`
	Gender   string     `json:"gender"`
	Phone    string     `json:"phone"`
	Email    string     `json:"email"`
	ClassID  *uuid.UUID `json:"class_id"`
}

type statusRequest struct {
	IsActive bool `json:"is_active"`
}

type classRequest struct {
	ClassID uuid.UUID `json:"class_id"`
}

type userResponse struct {
	ID                 uuid.UUID   `json:"id"`
	Role               access.Role `json:"role"`
	FullName           string      `json:"full_name"`
	Gender             *string     `json:"gender"`
	NISN               *string     `json:"nisn"`
	NIP                *string     `json:"nip"`
	Email              *string     `json:"email"`
	Phone              *string     `json:"phone"`
	IsActive           bool        `json:"is_active"`
	MustChangePassword bool        `json:"must_change_password"`
	LastLoginAt        *time.Time  `json:"last_login_at"`
	CreatedAt          time.Time   `json:"created_at"`
	ClassID            *uuid.UUID  `json:"class_id"`
	ClassName          *string     `json:"class_name"`
}

type createdResponse struct {
	User            userResponse `json:"user"`
	InitialPassword string       `json:"initial_password"`
}

type passwordResponse struct {
	TemporaryPassword string `json:"temporary_password"`
}

type rowErrorResponse struct {
	Line    int    `json:"line"`
	Field   string `json:"field"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

type rowSampleResponse struct {
	Line       int     `json:"line"`
	Identifier string  `json:"identifier"`
	FullName   string  `json:"full_name"`
	Gender     string  `json:"gender"`
	Email      *string `json:"email"`
	Phone      *string `json:"phone"`
	ClassName  *string `json:"class_name"`
}

type importResponse struct {
	ID             uuid.UUID           `json:"id"`
	Entity         string              `json:"entity"`
	Status         string              `json:"status"`
	FileName       string              `json:"file_name"`
	TotalRows      int                 `json:"total_rows"`
	ValidCount     int                 `json:"valid_count"`
	ErrorCount     int                 `json:"error_count"`
	Errors         []rowErrorResponse  `json:"errors"`
	Sample         []rowSampleResponse `json:"sample"`
	FailureCode    *string             `json:"failure_code"`
	FailureMessage *string             `json:"failure_message"`
	CreatedAt      time.Time           `json:"created_at"`
	CommittedAt    *time.Time          `json:"committed_at"`
}

func toUser(u User) userResponse {
	return userResponse{
		ID: u.ID, Role: u.Role, FullName: u.FullName, Gender: u.Gender, NISN: u.NISN, NIP: u.NIP, Email: u.Email, Phone: u.Phone, IsActive: u.IsActive,
		MustChangePassword: u.MustChangePassword, LastLoginAt: u.LastLoginAt, CreatedAt: u.CreatedAt,
		ClassID: u.ClassID, ClassName: u.ClassName,
	}
}

func fieldLimit(field string) int {
	switch field {
	case columnFullName:
		return config.MaxNameLen
	case columnEmail:
		return config.MaxEmailLen
	case columnPhone:
		return config.MaxPhoneLen
	default:
		return config.MaxIdentifierLen
	}
}

func toImport(job ImportJob) importResponse {
	out := importResponse{
		ID: job.ID, Entity: job.Entity, Status: job.Status, FileName: job.FileName, TotalRows: job.TotalRows,
		ValidCount: len(job.Rows), ErrorCount: len(job.Errors), FailureCode: job.FailureCode,
		CreatedAt: job.CreatedAt, CommittedAt: job.CommittedAt,
		Errors: make([]rowErrorResponse, 0, min(len(job.Errors), config.MaxImportErrorsShown)),
		Sample: make([]rowSampleResponse, 0, min(len(job.Rows), importSampleSize)),
	}
	for _, problem := range job.Errors[:min(len(job.Errors), config.MaxImportErrorsShown)] {
		out.Errors = append(out.Errors, rowErrorResponse{
			Line: problem.Line, Field: problem.Field, Code: problem.Code,
			Message: i18n.T(problem.Code, map[string]any{"max": fieldLimit(problem.Field)}),
		})
	}
	for _, row := range job.Rows[:min(len(job.Rows), importSampleSize)] {
		sample := rowSampleResponse{Line: row.Line, Identifier: row.Identifier, FullName: row.FullName, Gender: row.Gender, Email: row.Email, Phone: row.Phone}
		if row.ClassName != "" {
			name := row.ClassName
			sample.ClassName = &name
		}
		out.Sample = append(out.Sample, sample)
	}
	if job.FailureCode != nil {
		message := i18n.T(*job.FailureCode, nil)
		out.FailureMessage = &message
	}
	return out
}
