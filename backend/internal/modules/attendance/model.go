package attendance

import (
	"time"

	"github.com/google/uuid"

	"pjj/internal/platform/database/query"
	"pjj/internal/platform/fault"
)

const (
	StatusPresent = "present"
	StatusExcused = "excused"
	StatusSick    = "sick"
	StatusAbsent  = "absent"

	SourceSelf    = "self"
	SourceTeacher = "teacher"
	SourceSystem  = "system"

	codeStatus    = "attendance.status_invalid"
	codeCloseTime = "attendance.close_time_invalid"
	auditEntity   = "attendance_record"
	auditAction   = "attendance.record_changed"
)

var (
	errAlreadyOpen = fault.New(fault.Conflict, "attendance.already_open")
	errNotOpen     = fault.New(fault.Conflict, "attendance.not_open")
	errFinalized   = fault.New(fault.Conflict, "attendance.finalized")
	errNotInRoster = fault.New(fault.Invalid, "attendance.student_not_in_classroom")
)

type Session struct {
	ID          uuid.UUID
	MeetingID   uuid.UUID
	ClassroomID uuid.UUID
	OpensAt     time.Time
	ClosesAt    time.Time
	FinalizedAt *time.Time
}

func (s Session) OpenAt(now time.Time) bool {
	return s.FinalizedAt == nil && !now.Before(s.OpensAt) && now.Before(s.ClosesAt)
}

type Record struct {
	ID         uuid.UUID
	SessionID  uuid.UUID
	StudentID  uuid.UUID
	Status     string
	Source     string
	Note       *string
	RecordedAt time.Time
	UpdatedAt  time.Time
}

type RosterEntry struct {
	StudentID   uuid.UUID
	StudentName string
	Record      *Record
}

type View struct {
	Session Session
	Mine    *Record
	Roster  []RosterEntry
	Open    bool
}

type OpenInput struct {
	OpensAt  *time.Time
	ClosesAt *time.Time
}

type Change struct {
	Status string
	Note   string
}

func validStatus(status string) bool {
	switch status {
	case StatusPresent, StatusExcused, StatusSick, StatusAbsent:
		return true
	}
	return false
}

func sessionFromRow(row query.AttendanceSession) Session {
	return Session{
		ID: row.ID, MeetingID: row.MeetingID, ClassroomID: row.ClassroomID, OpensAt: row.OpensAt,
		ClosesAt: row.ClosesAt, FinalizedAt: row.FinalizedAt,
	}
}

func recordFromRow(row query.AttendanceRecord) Record {
	return Record{
		ID: row.ID, SessionID: row.SessionID, StudentID: row.StudentID, Status: row.Status, Source: row.Source,
		Note: row.Note, RecordedAt: row.RecordedAt, UpdatedAt: row.UpdatedAt,
	}
}
