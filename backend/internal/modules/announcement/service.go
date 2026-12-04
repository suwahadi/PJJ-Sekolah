package announcement

import (
	"context"
	"slices"
	"strings"

	"github.com/google/uuid"

	"pjj/internal/modules/academic"
	"pjj/internal/modules/classroom"
	"pjj/internal/modules/notification"
	"pjj/internal/platform/access"
	"pjj/internal/platform/clock"
	"pjj/internal/platform/config"
	"pjj/internal/platform/database"
	"pjj/internal/platform/fault"
)

type Classrooms interface {
	Access(ctx context.Context, actor access.Actor, classroomID uuid.UUID) (classroom.Membership, error)
	Classrooms(ctx context.Context, actor access.Actor, semesterID *uuid.UUID) ([]classroom.Assignment, error)
	StudentIDs(ctx context.Context, classroomID uuid.UUID) ([]uuid.UUID, error)
}

type Academic interface {
	Class(ctx context.Context, id uuid.UUID) (academic.Class, error)
	HomeroomClassID(ctx context.Context, teacherID uuid.UUID) (*uuid.UUID, error)
	ActiveClassForStudent(ctx context.Context, studentID uuid.UUID) (*uuid.UUID, error)
	ClassStudentIDs(ctx context.Context, classID uuid.UUID) ([]uuid.UUID, error)
}

type Users interface {
	ActiveIDs(ctx context.Context, roles ...access.Role) ([]uuid.UUID, error)
}

type Notifier interface {
	Notify(ctx context.Context, e notification.Event) error
}

type Deps struct {
	Repo       *Repository
	DB         *database.DB
	Classrooms Classrooms
	Academic   Academic
	Users      Users
	Notifier   Notifier
	Clock      clock.Clock
}

type Service struct {
	repo       *Repository
	db         *database.DB
	classrooms Classrooms
	academic   Academic
	users      Users
	notifier   Notifier
	clock      clock.Clock
}

func NewService(d Deps) *Service {
	return &Service{repo: d.Repo, db: d.DB, classrooms: d.Classrooms, academic: d.Academic, users: d.Users, notifier: d.Notifier, clock: d.Clock}
}

func isNotFound(err error) bool {
	e, ok := fault.As(err)
	return ok && e.Kind == fault.NotFound
}

func ignoreNotFound(err error) error {
	if isNotFound(err) {
		return nil
	}
	return err
}

func targetError(err error) error {
	if isNotFound(err) {
		return fault.New(fault.Invalid, fault.CodeValidation).WithField("target_ids", codeTargets)
	}
	return err
}

func (s *Service) viewer(ctx context.Context, actor access.Actor) (Viewer, error) {
	v := Viewer{Actor: actor}
	if actor.IsAdmin() {
		return v, nil
	}
	rooms, err := s.classrooms.Classrooms(ctx, actor, nil)
	if err := ignoreNotFound(err); err != nil {
		return Viewer{}, err
	}
	for _, room := range rooms {
		v.ClassroomIDs = append(v.ClassroomIDs, room.ID)
		if actor.IsTeacher() && !slices.Contains(v.ClassIDs, room.ClassID) {
			v.ClassIDs = append(v.ClassIDs, room.ClassID)
		}
	}
	var classID *uuid.UUID
	if actor.IsTeacher() {
		classID, err = s.academic.HomeroomClassID(ctx, actor.UserID)
	} else {
		classID, err = s.academic.ActiveClassForStudent(ctx, actor.UserID)
	}
	if err != nil {
		return Viewer{}, err
	}
	if classID != nil && !slices.Contains(v.ClassIDs, *classID) {
		v.ClassIDs = append(v.ClassIDs, *classID)
	}
	return v, nil
}

func (s *Service) List(ctx context.Context, actor access.Actor, filter Filter, page database.Page) ([]Announcement, error) {
	switch filter.Scope {
	case "", ScopeFeed:
		v, err := s.viewer(ctx, actor)
		if err != nil {
			return nil, err
		}
		return s.repo.Feed(ctx, FeedQuery{Viewer: v, Pinned: filter.Pinned, Page: page, Now: s.clock.Now()})
	case ScopeManaged:
		if actor.IsStudent() {
			return nil, fault.ErrForbidden
		}
		var author *uuid.UUID
		if !actor.IsAdmin() {
			author = &actor.UserID
		}
		return s.repo.Managed(ctx, author, filter.Pinned, page)
	default:
		return nil, fault.New(fault.Invalid, fault.CodeValidation).WithField("scope", codeScope)
	}
}

func (s *Service) Get(ctx context.Context, actor access.Actor, id uuid.UUID) (Announcement, error) {
	item, err := s.repo.Get(ctx, id)
	if err != nil {
		return Announcement{}, err
	}
	if item.ManageableBy(actor) {
		return item, nil
	}
	if item.State(s.clock.Now()) != StateActive {
		return Announcement{}, fault.ErrNotFound
	}
	v, err := s.viewer(ctx, actor)
	if err != nil {
		return Announcement{}, err
	}
	if !item.VisibleTo(v) {
		return Announcement{}, fault.ErrNotFound
	}
	return item, nil
}

func (s *Service) normalize(in Input) (Input, error) {
	in.Title = strings.TrimSpace(in.Title)
	in.Body = strings.TrimSpace(in.Body)
	var fields fault.Fields
	fields.Text("title", in.Title, true, config.MaxNameLen)
	fields.Text("body", in.Body, true, config.MaxMessageLen)
	fields.Check(validAudience(in.Audience), "audience", codeAudience)
	in.TargetIDs = uniqueIDs(in.TargetIDs)
	if targeted(in.Audience) {
		fields.Check(len(in.TargetIDs) > 0, "target_ids", codeTargets)
		if len(in.TargetIDs) > config.MaxAnnouncementTargets {
			fields.AddWith("target_ids", fault.CodeOutOfRange, map[string]any{"min": 1, "max": config.MaxAnnouncementTargets})
		}
	} else {
		in.TargetIDs = nil
	}
	if in.VisibleFrom == nil {
		now := s.clock.Now()
		in.VisibleFrom = &now
	}
	fields.Check(in.VisibleUntil == nil || in.VisibleUntil.After(*in.VisibleFrom), "visible_until", codeWindow)
	return in, fields.Err()
}

func uniqueIDs(ids []uuid.UUID) []uuid.UUID {
	out := make([]uuid.UUID, 0, len(ids))
	for _, id := range ids {
		if !slices.Contains(out, id) {
			out = append(out, id)
		}
	}
	return out
}

func (s *Service) authorize(ctx context.Context, actor access.Actor, in Input) error {
	switch in.Audience {
	case AudienceClasses:
		return s.authorizeClasses(ctx, actor, in.TargetIDs)
	case AudienceClassrooms:
		return s.authorizeClassrooms(ctx, actor, in.TargetIDs)
	default:
		if !actor.IsAdmin() {
			return errAudienceForbidden
		}
		return nil
	}
}

func (s *Service) authorizeClasses(ctx context.Context, actor access.Actor, ids []uuid.UUID) error {
	if actor.IsAdmin() {
		for _, id := range ids {
			if _, err := s.academic.Class(ctx, id); err != nil {
				return targetError(err)
			}
		}
		return nil
	}
	homeroom, err := s.academic.HomeroomClassID(ctx, actor.UserID)
	if err != nil {
		return err
	}
	if homeroom == nil || len(ids) != 1 || ids[0] != *homeroom {
		return errAudienceForbidden
	}
	return nil
}

func (s *Service) authorizeClassrooms(ctx context.Context, actor access.Actor, ids []uuid.UUID) error {
	for _, id := range ids {
		membership, err := s.classrooms.Access(ctx, actor, id)
		if err != nil {
			return targetError(err)
		}
		if !membership.CanManage() {
			return errAudienceForbidden
		}
	}
	return nil
}

func (s *Service) Create(ctx context.Context, actor access.Actor, in Input) (Announcement, error) {
	in, err := s.normalize(in)
	if err != nil {
		return Announcement{}, err
	}
	if err := s.authorize(ctx, actor, in); err != nil {
		return Announcement{}, err
	}
	var id uuid.UUID
	err = s.db.InTx(ctx, func(ctx context.Context) error {
		if id, err = s.repo.Create(ctx, actor.UserID, in); err != nil {
			return err
		}
		if err := s.repo.ReplaceTargets(ctx, id, in.Audience, in.TargetIDs); err != nil {
			return err
		}
		return s.announce(ctx, id, in)
	})
	if err != nil {
		return Announcement{}, err
	}
	return s.repo.Get(ctx, id)
}

func (s *Service) Update(ctx context.Context, actor access.Actor, id uuid.UUID, in Input) (Announcement, error) {
	current, err := s.repo.Get(ctx, id)
	if err != nil {
		return Announcement{}, err
	}
	if !current.ManageableBy(actor) {
		return Announcement{}, errNotAuthor
	}
	if in.VisibleFrom == nil {
		in.VisibleFrom = &current.VisibleFrom
	}
	if in, err = s.normalize(in); err != nil {
		return Announcement{}, err
	}
	if err := s.authorize(ctx, actor, in); err != nil {
		return Announcement{}, err
	}
	err = s.db.InTx(ctx, func(ctx context.Context) error {
		if err := s.repo.Update(ctx, id, in); err != nil {
			return err
		}
		if err := s.repo.ReplaceTargets(ctx, id, in.Audience, in.TargetIDs); err != nil {
			return err
		}
		return s.announce(ctx, id, in)
	})
	if err != nil {
		return Announcement{}, err
	}
	return s.repo.Get(ctx, id)
}

func (s *Service) Delete(ctx context.Context, actor access.Actor, id uuid.UUID) error {
	current, err := s.repo.Get(ctx, id)
	if err != nil {
		return err
	}
	if !current.ManageableBy(actor) {
		return errNotAuthor
	}
	return s.repo.Delete(ctx, id)
}
