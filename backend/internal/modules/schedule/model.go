package schedule

import (
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"pjj/internal/platform/database/query"
	"pjj/internal/platform/fault"
)

const (
	codeWeekday    = "schedule.weekday_invalid"
	codeTime       = "schedule.time_invalid"
	codeTimeRange  = "schedule.time_range_invalid"
	codeMeetingURL = "schedule.meeting_url_invalid"
	minutesPerDay  = 24 * 60
)

var (
	errTeacherConflict = fault.New(fault.Conflict, "schedule.teacher_conflict")
	errClassConflict   = fault.New(fault.Conflict, "schedule.class_conflict")
)

type Clock int

func ParseClock(raw string) (Clock, bool) {
	parsed, err := time.Parse("15:04", strings.TrimSpace(raw))
	if err != nil {
		return 0, false
	}
	return Clock(parsed.Hour()*60 + parsed.Minute()), true
}

func (c Clock) String() string {
	return fmt.Sprintf("%02d:%02d", int(c)/60, int(c)%60)
}

func (c Clock) pg() pgtype.Time {
	return pgtype.Time{Microseconds: int64(c) * int64(time.Minute/time.Microsecond), Valid: true}
}

func clockFromPG(t pgtype.Time) Clock {
	return Clock(t.Microseconds / int64(time.Minute/time.Microsecond))
}

func (c Clock) On(day time.Time) time.Time {
	return time.Date(day.Year(), day.Month(), day.Day(), int(c)/60, int(c)%60, 0, 0, day.Location())
}

type Schedule struct {
	ID          uuid.UUID
	ClassroomID uuid.UUID
	Weekday     int
	Start       Clock
	End         Clock
	MeetingURL  *string
}

type Input struct {
	Weekday    int
	Start      string
	End        string
	MeetingURL string
}

type TodayItem struct {
	Schedule
	ClassName   string
	SubjectName string
	TeacherName string
	StartsAt    time.Time
	EndsAt      time.Time
	JoinOpensAt time.Time
	CanJoin     bool
}

func fromRow(row query.Schedule) Schedule {
	return Schedule{
		ID: row.ID, ClassroomID: row.ClassroomID, Weekday: int(row.Weekday), Start: clockFromPG(row.StartTime),
		End: clockFromPG(row.EndTime), MeetingURL: row.MeetingUrl,
	}
}

func validMeetingURL(raw string) bool {
	parsed, err := url.Parse(raw)
	return err == nil && parsed.Scheme == "https" && parsed.Host != ""
}

func isoWeekday(t time.Time) int {
	if t.Weekday() == time.Sunday {
		return 7
	}
	return int(t.Weekday())
}
