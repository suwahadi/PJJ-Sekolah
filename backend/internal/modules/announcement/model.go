package announcement

import (
	"slices"
	"time"

	"github.com/google/uuid"

	"pjj/internal/platform/access"
	"pjj/internal/platform/fault"
)

const (
	AudienceAll        = "all"
	AudienceTeachers   = "teachers"
	AudienceStudents   = "students"
	AudienceClasses    = "classes"
	AudienceClassrooms = "classrooms"

	StateScheduled = "scheduled"
	StateActive    = "active"
	StateExpired   = "expired"

	ScopeFeed    = "feed"
	ScopeManaged = "managed"
)

const (
	codeAudience = "announcement.audience_invalid"
	codeTargets  = "announcement.targets_invalid"
	codeWindow   = "announcement.window_invalid"
	codeScope    = "announcement.scope_invalid"
)

var (
	errAudienceForbidden = fault.New(fault.Forbidden, "announcement.audience_forbidden")
	errNotAuthor         = fault.New(fault.Forbidden, "announcement.not_author")
)

type Target struct {
	ClassID     *uuid.UUID
	ClassroomID *uuid.UUID
	ClassName   string
	SubjectName *string
}

func (t Target) ID() uuid.UUID {
	if t.ClassID != nil {
		return *t.ClassID
	}
	return *t.ClassroomID
}

type Announcement struct {
	ID           uuid.UUID
	Title        string
	Body         string
	Audience     string
	Pinned       bool
	VisibleFrom  time.Time
	VisibleUntil *time.Time
	AuthorID     uuid.UUID
	AuthorName   string
	CreatedAt    time.Time
	UpdatedAt    time.Time
	Targets      []Target
}

func (a Announcement) State(now time.Time) string {
	switch {
	case now.Before(a.VisibleFrom):
		return StateScheduled
	case a.VisibleUntil != nil && !now.Before(*a.VisibleUntil):
		return StateExpired
	default:
		return StateActive
	}
}

func (a Announcement) ManageableBy(actor access.Actor) bool {
	return actor.IsAdmin() || a.AuthorID == actor.UserID
}

type Viewer struct {
	Actor        access.Actor
	ClassIDs     []uuid.UUID
	ClassroomIDs []uuid.UUID
}

func (v Viewer) roleAudience() string {
	switch v.Actor.Role {
	case access.RoleTeacher:
		return AudienceTeachers
	case access.RoleStudent:
		return AudienceStudents
	default:
		return ""
	}
}

func (a Announcement) VisibleTo(v Viewer) bool {
	if a.ManageableBy(v.Actor) || a.Audience == AudienceAll || a.Audience == v.roleAudience() {
		return true
	}
	for _, target := range a.Targets {
		if target.ClassID != nil && slices.Contains(v.ClassIDs, *target.ClassID) {
			return true
		}
		if target.ClassroomID != nil && slices.Contains(v.ClassroomIDs, *target.ClassroomID) {
			return true
		}
	}
	return false
}

func targeted(audience string) bool {
	return audience == AudienceClasses || audience == AudienceClassrooms
}

func validAudience(audience string) bool {
	switch audience {
	case AudienceAll, AudienceTeachers, AudienceStudents, AudienceClasses, AudienceClassrooms:
		return true
	}
	return false
}

type Input struct {
	Title        string
	Body         string
	Audience     string
	TargetIDs    []uuid.UUID
	Pinned       bool
	VisibleFrom  *time.Time
	VisibleUntil *time.Time
}

type Filter struct {
	Scope  string
	Pinned *bool
}
