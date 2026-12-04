package attendance

import (
	"context"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"

	"pjj/internal/modules/audit"
	"pjj/internal/modules/classroom"
	"pjj/internal/modules/notification"
	"pjj/internal/modules/setting"
	"pjj/internal/platform/access"
	"pjj/internal/platform/clock"
	"pjj/internal/platform/config"
	"pjj/internal/platform/database"
	"pjj/internal/platform/fault"
)

type Classrooms interface {
	Access(ctx context.Context, actor access.Actor, classroomID uuid.UUID) (classroom.Membership, error)
	Members(ctx context.Context, actor access.Actor, classroomID uuid.UUID) (classroom.Membership, []classroom.Member, error)
	StudentIDs(ctx context.Context, classroomID uuid.UUID) ([]uuid.UUID, error)
}

type Meetings interface {
	MeetingClassroom(ctx context.Context, meetingID uuid.UUID) (uuid.UUID, error)
}

type Settings interface {
	Int(ctx context.Context, key string) int
}

type Locks interface {
	Writable(ctx context.Context, actor access.Actor, classroomID uuid.UUID) error
}

type Auditor interface {
	Record(ctx context.Context, entry audit.Entry) error
}

type Notifier interface {
	Notify(ctx context.Context, e notification.Event) error
}

type Deps struct {
	Notifier   Notifier
	Locks      Locks
	Repo       *Repository
	DB         *database.DB
	Classrooms Classrooms
	Meetings   Meetings
	Settings   Settings
	Audit      Auditor
	Clock      clock.Clock
}

type Service struct {
	notifier   Notifier
	locks      Locks
	repo       *Repository
	db         *database.DB
	classrooms Classrooms
	meetings   Meetings
	settings   Settings
	audit      Auditor
	clock      clock.Clock
}

func NewService(d Deps) *Service {
	return &Service{
		locks: d.Locks, notifier: d.Notifier,
		repo: d.Repo, db: d.DB, classrooms: d.Classrooms, meetings: d.Meetings, settings: d.Settings, audit: d.Audit,
		clock: d.Clock,
	}
}

func (s *Service) manage(ctx context.Context, actor access.Actor, classroomID uuid.UUID) error {
	membership, err := s.classrooms.Access(ctx, actor, classroomID)
	if err != nil {
		return err
	}
	if !membership.CanManage() {
		return fault.ErrForbidden
	}
	return nil
}

func (s *Service) Open(ctx context.Context, actor access.Actor, meetingID uuid.UUID, in OpenInput) (Session, error) {
	classroomID, err := s.meetings.MeetingClassroom(ctx, meetingID)
	if err != nil {
		return Session{}, err
	}
	if err := s.manage(ctx, actor, classroomID); err != nil {
		return Session{}, err
	}
	now := s.clock.Now()
	opensAt := now
	if in.OpensAt != nil {
		opensAt = in.OpensAt.UTC()
	}
	closesAt := opensAt.Add(time.Duration(s.settings.Int(ctx, setting.KeyAttendanceOpenMinutes)) * time.Minute)
	if in.ClosesAt != nil {
		closesAt = in.ClosesAt.UTC()
	}
	var fields fault.Fields
	fields.Check(closesAt.After(opensAt) && closesAt.After(now), "closes_at", codeCloseTime)
	if err := fields.Err(); err != nil {
		return Session{}, err
	}
	var session Session
	err = s.db.InTx(ctx, func(ctx context.Context) error {
		if session, err = s.repo.Create(ctx, meetingID, classroomID, opensAt, closesAt, actor.UserID); err != nil {
			return err
		}
		return s.notifier.Notify(ctx, notification.Event{Topic: notification.TopicAttendance, EntityID: session.ID, At: opensAt})
	})
	if fault.HasCode(err, fault.ErrConflict.Code) {
		return Session{}, errAlreadyOpen
	}
	return session, err
}

func (s *Service) ForMeeting(ctx context.Context, actor access.Actor, meetingID uuid.UUID) (View, error) {
	classroomID, err := s.meetings.MeetingClassroom(ctx, meetingID)
	if err != nil {
		return View{}, err
	}
	if _, err := s.classrooms.Access(ctx, actor, classroomID); err != nil {
		return View{}, err
	}
	session, err := s.repo.ByMeeting(ctx, meetingID)
	if err != nil {
		return View{}, err
	}
	return s.view(ctx, actor, session)
}

func (s *Service) Get(ctx context.Context, actor access.Actor, id uuid.UUID) (View, error) {
	session, err := s.repo.Get(ctx, id)
	if err != nil {
		return View{}, err
	}
	return s.view(ctx, actor, session)
}

func (s *Service) view(ctx context.Context, actor access.Actor, session Session) (View, error) {
	membership, members, err := s.classrooms.Members(ctx, actor, session.ClassroomID)
	if err != nil {
		return View{}, err
	}
	out := View{Session: session, Open: session.OpenAt(s.clock.Now())}
	if membership.IsStudent {
		out.Mine, err = s.repo.StudentRecord(ctx, session.ID, actor.UserID)
		return out, err
	}
	records, err := s.repo.Records(ctx, session.ID)
	if err != nil {
		return View{}, err
	}
	out.Roster = make([]RosterEntry, len(members))
	for i, member := range members {
		entry := RosterEntry{StudentID: member.ID, StudentName: member.FullName}
		if record, ok := records[member.ID]; ok {
			entry.Record = &record
		}
		out.Roster[i] = entry
	}
	return out, nil
}

func (s *Service) CheckIn(ctx context.Context, actor access.Actor, id uuid.UUID) (Record, error) {
	session, err := s.repo.Get(ctx, id)
	if err != nil {
		return Record{}, err
	}
	membership, err := s.classrooms.Access(ctx, actor, session.ClassroomID)
	if err != nil {
		return Record{}, err
	}
	if !membership.IsStudent {
		return Record{}, fault.ErrForbidden
	}
	existing, err := s.repo.StudentRecord(ctx, session.ID, actor.UserID)
	if err != nil {
		return Record{}, err
	}
	if existing != nil && existing.Source == SourceSelf {
		return *existing, nil
	}
	now := s.clock.Now()
	if !session.OpenAt(now) {
		return Record{}, errNotOpen
	}
	if existing != nil {
		return *existing, nil
	}
	record, inserted, err := s.repo.InsertIfAbsent(ctx, session.ID, actor.UserID, StatusPresent, SourceSelf, now, nil)
	if err != nil || inserted {
		return record, err
	}
	existing, err = s.repo.StudentRecord(ctx, session.ID, actor.UserID)
	if err != nil {
		return Record{}, err
	}
	if existing == nil {
		return Record{}, fault.ErrConflict
	}
	return *existing, nil
}

func (s *Service) Close(ctx context.Context, actor access.Actor, id uuid.UUID) (Session, error) {
	session, err := s.repo.Get(ctx, id)
	if err != nil {
		return Session{}, err
	}
	if err := s.manage(ctx, actor, session.ClassroomID); err != nil {
		return Session{}, err
	}
	if session.FinalizedAt != nil {
		return Session{}, errFinalized
	}
	now := s.clock.Now()
	if session.OpensAt.After(now) {
		return Session{}, errNotOpen
	}
	closesAt := now
	if !closesAt.After(session.OpensAt) {
		closesAt = session.OpensAt.Add(time.Millisecond)
	}
	err = s.db.InTx(ctx, func(ctx context.Context) error {
		if err := s.repo.Close(ctx, id, closesAt); err != nil {
			return err
		}
		current, err := s.repo.Get(ctx, id)
		if err != nil {
			return err
		}
		return s.finalize(ctx, current, now)
	})
	if err != nil {
		return Session{}, err
	}
	return s.repo.Get(ctx, id)
}

func parseChange(in Change) (Change, error) {
	in.Note = strings.TrimSpace(in.Note)
	var fields fault.Fields
	fields.Check(validStatus(in.Status), "status", codeStatus)
	fields.Text("note", in.Note, false, config.MaxNoteLen)
	return in, fields.Err()
}

func (s *Service) UpdateRecord(ctx context.Context, actor access.Actor, recordID uuid.UUID, in Change) (Record, error) {
	before, err := s.repo.Record(ctx, recordID)
	if err != nil {
		return Record{}, err
	}
	session, err := s.repo.Get(ctx, before.SessionID)
	if err != nil {
		return Record{}, err
	}
	return s.write(ctx, actor, session, before.StudentID, &before, in)
}

func (s *Service) SetStudent(ctx context.Context, actor access.Actor, sessionID, studentID uuid.UUID, in Change) (Record, error) {
	session, err := s.repo.Get(ctx, sessionID)
	if err != nil {
		return Record{}, err
	}
	if err := s.manage(ctx, actor, session.ClassroomID); err != nil {
		return Record{}, err
	}
	roster, err := s.classrooms.StudentIDs(ctx, session.ClassroomID)
	if err != nil {
		return Record{}, err
	}
	if !slices.Contains(roster, studentID) {
		return Record{}, errNotInRoster
	}
	before, err := s.repo.StudentRecord(ctx, sessionID, studentID)
	if err != nil {
		return Record{}, err
	}
	return s.write(ctx, actor, session, studentID, before, in)
}

func (s *Service) write(ctx context.Context, actor access.Actor, session Session, studentID uuid.UUID, before *Record, in Change) (Record, error) {
	if err := s.manage(ctx, actor, session.ClassroomID); err != nil {
		return Record{}, err
	}
	change, err := parseChange(in)
	if err != nil {
		return Record{}, err
	}
	var saved Record
	err = s.db.InTx(ctx, func(ctx context.Context) error {
		if err := s.locks.Writable(ctx, actor, session.ClassroomID); err != nil {
			return err
		}
		saved, err = s.repo.Upsert(ctx, session.ID, studentID, change, s.clock.Now(), actor.UserID)
		if err != nil {
			return err
		}
		entry := audit.Entry{Actor: actor, Action: auditAction, Entity: auditEntity, EntityID: saved.ID.String(), After: snapshot(saved)}
		if before != nil {
			entry.Before = snapshot(*before)
		}
		return s.audit.Record(ctx, entry)
	})
	return saved, err
}

func snapshot(r Record) map[string]any {
	return map[string]any{"session_id": r.SessionID, "student_id": r.StudentID, "status": r.Status, "source": r.Source, "note": r.Note}
}

func (s *Service) finalize(ctx context.Context, session Session, now time.Time) error {
	students, err := s.classrooms.StudentIDs(ctx, session.ClassroomID)
	if err != nil {
		return err
	}
	for _, studentID := range students {
		if _, _, err := s.repo.InsertIfAbsent(ctx, session.ID, studentID, StatusAbsent, SourceSystem, session.ClosesAt, nil); err != nil {
			return err
		}
	}
	return s.repo.MarkFinalized(ctx, session.ID, now)
}

func (s *Service) FinalizeDue(ctx context.Context) (int, error) {
	now := s.clock.Now()
	due, err := s.repo.Due(ctx, now, config.AttendanceFinalizeBatch)
	if err != nil {
		return 0, err
	}
	for _, session := range due {
		if err := s.db.InTx(ctx, func(ctx context.Context) error { return s.finalize(ctx, session, now) }); err != nil {
			return 0, err
		}
	}
	return len(due), nil
}

func (s *Service) NotificationTarget(ctx context.Context, id uuid.UUID, now time.Time) (notification.Delivery, bool, error) {
	session, err := s.repo.Get(ctx, id)
	if err != nil || !session.OpenAt(now) {
		return notification.Delivery{}, false, err
	}
	return notification.Delivery{Type: setting.EventAttendanceOpened, ClassroomID: &session.ClassroomID, ToClassroom: true}, true, nil
}
