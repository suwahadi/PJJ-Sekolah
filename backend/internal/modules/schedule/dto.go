package schedule

import (
	"time"

	"github.com/google/uuid"
)

type scheduleRequest struct {
	Weekday    int    `json:"weekday"`
	StartTime  string `json:"start_time"`
	EndTime    string `json:"end_time"`
	MeetingURL string `json:"meeting_url"`
}

type scheduleResponse struct {
	ID          uuid.UUID `json:"id"`
	ClassroomID uuid.UUID `json:"classroom_id"`
	Weekday     int       `json:"weekday"`
	StartTime   string    `json:"start_time"`
	EndTime     string    `json:"end_time"`
	MeetingURL  *string   `json:"meeting_url"`
}

type todayResponse struct {
	scheduleResponse
	ClassName   string    `json:"class_name"`
	SubjectName string    `json:"subject_name"`
	TeacherName string    `json:"teacher_name"`
	StartsAt    time.Time `json:"starts_at"`
	EndsAt      time.Time `json:"ends_at"`
	JoinOpensAt time.Time `json:"join_opens_at"`
	CanJoin     bool      `json:"can_join"`
}

func toSchedule(s Schedule) scheduleResponse {
	return scheduleResponse{
		ID: s.ID, ClassroomID: s.ClassroomID, Weekday: s.Weekday, StartTime: s.Start.String(), EndTime: s.End.String(),
		MeetingURL: s.MeetingURL,
	}
}

func toToday(item TodayItem) todayResponse {
	return todayResponse{
		scheduleResponse: toSchedule(item.Schedule), ClassName: item.ClassName, SubjectName: item.SubjectName,
		TeacherName: item.TeacherName, StartsAt: item.StartsAt, EndsAt: item.EndsAt, JoinOpensAt: item.JoinOpensAt,
		CanJoin: item.CanJoin,
	}
}

func (r scheduleRequest) input() Input {
	return Input{Weekday: r.Weekday, Start: r.StartTime, End: r.EndTime, MeetingURL: r.MeetingURL}
}
