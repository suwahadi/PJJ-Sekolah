package attendance

import (
	"time"

	"github.com/google/uuid"
)

type openRequest struct {
	OpensAt  *time.Time `json:"opens_at"`
	ClosesAt *time.Time `json:"closes_at"`
}

type changeRequest struct {
	Status string `json:"status"`
	Note   string `json:"note"`
}

type sessionResponse struct {
	ID          uuid.UUID  `json:"id"`
	MeetingID   uuid.UUID  `json:"meeting_id"`
	ClassroomID uuid.UUID  `json:"classroom_id"`
	OpensAt     time.Time  `json:"opens_at"`
	ClosesAt    time.Time  `json:"closes_at"`
	FinalizedAt *time.Time `json:"finalized_at"`
}

type recordResponse struct {
	ID         uuid.UUID `json:"id"`
	SessionID  uuid.UUID `json:"session_id"`
	StudentID  uuid.UUID `json:"student_id"`
	Status     string    `json:"status"`
	Source     string    `json:"source"`
	Note       *string   `json:"note"`
	RecordedAt time.Time `json:"recorded_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type rosterResponse struct {
	StudentID   uuid.UUID       `json:"student_id"`
	StudentName string          `json:"student_name"`
	Record      *recordResponse `json:"record"`
}

type viewResponse struct {
	Session sessionResponse  `json:"session"`
	IsOpen  bool             `json:"is_open"`
	Mine    *recordResponse  `json:"my_record,omitempty"`
	Roster  []rosterResponse `json:"roster,omitempty"`
}

func toSession(s Session) sessionResponse {
	return sessionResponse(s)
}

func toRecord(r Record) recordResponse {
	return recordResponse(r)
}

func optionalRecord(r *Record) *recordResponse {
	if r == nil {
		return nil
	}
	out := toRecord(*r)
	return &out
}

func toView(v View) viewResponse {
	out := viewResponse{Session: toSession(v.Session), IsOpen: v.Open, Mine: optionalRecord(v.Mine)}
	if v.Roster != nil {
		out.Roster = make([]rosterResponse, len(v.Roster))
		for i, entry := range v.Roster {
			out.Roster[i] = rosterResponse{StudentID: entry.StudentID, StudentName: entry.StudentName, Record: optionalRecord(entry.Record)}
		}
	}
	return out
}
