package schedule

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"

	"pjj/internal/modules/classroom"
	"pjj/internal/modules/setting"
	"pjj/internal/platform/access"
	"pjj/internal/platform/clock"
	"pjj/internal/platform/config"
	"pjj/internal/platform/database"
	"pjj/internal/platform/fault"
)

type Classrooms interface {
	Access(ctx context.Context, actor access.Actor, classroomID uuid.UUID) (classroom.Membership, error)
}

type Academic interface {
	ActiveSemesterID(ctx context.Context) (uuid.UUID, error)
}

type Settings interface {
	Int(ctx context.Context, key string) int
	Location(ctx context.Context) *time.Location
}

type Deps struct {
	Repo       *Repository
	DB         *database.DB
	Classrooms Classrooms
	Academic   Academic
	Settings   Settings
	Clock      clock.Clock
}

type Service struct {
	repo       *Repository
	db         *database.DB
	classrooms Classrooms
	academic   Academic
	settings   Settings
	clock      clock.Clock
}

func NewService(d Deps) *Service {
	return &Service{repo: d.Repo, db: d.DB, classrooms: d.Classrooms, academic: d.Academic, settings: d.Settings, clock: d.Clock}
}

type parsed struct {
	weekday    int
	start, end Clock
	meetingURL *string
}

func parse(in Input) (parsed, error) {
	var fields fault.Fields
	fields.Check(in.Weekday >= 1 && in.Weekday <= 7, "weekday", codeWeekday)
	start, okStart := ParseClock(in.Start)
	end, okEnd := ParseClock(in.End)
	fields.Check(okStart, "start_time", codeTime)
	fields.Check(okEnd, "end_time", codeTime)
	if okStart && okEnd && end <= start {
		fields.Add("end_time", codeTimeRange)
	}
	out := parsed{weekday: in.Weekday, start: start, end: end}
	if raw := strings.TrimSpace(in.MeetingURL); raw != "" {
		fields.Text("meeting_url", raw, false, config.MaxURLLen)
		fields.Check(validMeetingURL(raw), "meeting_url", codeMeetingURL)
		out.meetingURL = &raw
	}
	return out, fields.Err()
}

func (s *Service) manage(ctx context.Context, actor access.Actor, classroomID uuid.UUID) (classroom.Membership, error) {
	membership, err := s.classrooms.Access(ctx, actor, classroomID)
	if err != nil {
		return classroom.Membership{}, err
	}
	if !membership.CanManage() {
		return classroom.Membership{}, fault.ErrForbidden
	}
	return membership, nil
}

func (s *Service) List(ctx context.Context, actor access.Actor, classroomID uuid.UUID) ([]Schedule, error) {
	if _, err := s.classrooms.Access(ctx, actor, classroomID); err != nil {
		return nil, err
	}
	return s.repo.ForClassroom(ctx, classroomID)
}

func (s *Service) Create(ctx context.Context, actor access.Actor, classroomID uuid.UUID, in Input) (Schedule, error) {
	membership, err := s.manage(ctx, actor, classroomID)
	if err != nil {
		return Schedule{}, err
	}
	p, err := parse(in)
	if err != nil {
		return Schedule{}, err
	}
	var created Schedule
	err = s.db.InTx(ctx, func(ctx context.Context) error {
		if err := s.repo.Lock(ctx, membership.Classroom.SemesterID); err != nil {
			return err
		}
		if err := s.repo.Conflict(ctx, classroomID, p.weekday, p.start, p.end, nil); err != nil {
			return err
		}
		created, err = s.repo.Create(ctx, classroomID, p.weekday, p.start, p.end, p.meetingURL)
		return err
	})
	return created, err
}

func (s *Service) Update(ctx context.Context, actor access.Actor, id uuid.UUID, in Input) (Schedule, error) {
	current, err := s.repo.Get(ctx, id)
	if err != nil {
		return Schedule{}, err
	}
	membership, err := s.manage(ctx, actor, current.ClassroomID)
	if err != nil {
		return Schedule{}, err
	}
	p, err := parse(in)
	if err != nil {
		return Schedule{}, err
	}
	var updated Schedule
	err = s.db.InTx(ctx, func(ctx context.Context) error {
		if err := s.repo.Lock(ctx, membership.Classroom.SemesterID); err != nil {
			return err
		}
		if err := s.repo.Conflict(ctx, current.ClassroomID, p.weekday, p.start, p.end, &id); err != nil {
			return err
		}
		updated, err = s.repo.Update(ctx, id, p.weekday, p.start, p.end, p.meetingURL, s.clock.Now())
		return err
	})
	return updated, err
}

func (s *Service) Delete(ctx context.Context, actor access.Actor, id uuid.UUID) error {
	current, err := s.repo.Get(ctx, id)
	if err != nil {
		return err
	}
	if _, err := s.manage(ctx, actor, current.ClassroomID); err != nil {
		return err
	}
	return s.repo.Delete(ctx, id)
}

func (s *Service) Today(ctx context.Context, actor access.Actor) ([]TodayItem, error) {
	if actor.Role == access.RoleAdmin {
		return []TodayItem{}, nil
	}
	semesterID, err := s.academic.ActiveSemesterID(ctx)
	if err != nil {
		return nil, err
	}
	now := s.clock.Now()
	local := now.In(s.settings.Location(ctx))
	weekday := isoWeekday(local)
	var rows []dayRow
	if actor.Role == access.RoleTeacher {
		rows, err = s.repo.ForTeacherDay(ctx, semesterID, actor.UserID, weekday)
	} else {
		rows, err = s.repo.ForStudentDay(ctx, semesterID, actor.UserID, weekday)
	}
	if err != nil {
		return nil, err
	}
	lead := time.Duration(s.settings.Int(ctx, setting.KeyJoinLeadMinutes)) * time.Minute
	out := make([]TodayItem, len(rows))
	for i, row := range rows {
		item := TodayItem{Schedule: fromRow(row.schedule), ClassName: row.className, SubjectName: row.subjectName, TeacherName: row.teacherName}
		item.StartsAt = item.Start.On(local).UTC()
		item.EndsAt = item.End.On(local).UTC()
		item.JoinOpensAt = item.StartsAt.Add(-lead)
		item.CanJoin = item.MeetingURL != nil && !now.Before(item.JoinOpensAt) && now.Before(item.EndsAt)
		out[i] = item
	}
	return out, nil
}
