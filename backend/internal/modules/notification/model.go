package notification

import (
	"context"
	"time"

	"github.com/google/uuid"

	"pjj/internal/platform/fault"
	"pjj/internal/platform/i18n"
)

const (
	TopicMaterial        = "material"
	TopicAssignment      = "assignment"
	TopicAssignmentDue   = "assignment_due"
	TopicSubmissionGrade = "submission_grade"
	TopicAttemptGrade    = "attempt_grade"
	TopicAttendance      = "attendance"
	TopicAnnouncement    = "announcement"
	TopicBackupFailed    = "backup_failed"
	TopicBackupReminder  = "backup_reminder"

	messagePrefix = "notification."
	linkPrefix    = "/notifications/"
	urgencyNormal = "normal"
)

const (
	codeEvents   = "notification.events_invalid"
	codeEndpoint = "notification.endpoint_invalid"
	codeKeys     = "notification.keys_invalid"
)

var (
	errPushDisabled         = fault.New(fault.Conflict, "notification.push_disabled")
	errNotificationNotFound = fault.New(fault.NotFound, "common.not_found")
)

type Event struct {
	Topic    string
	EntityID uuid.UUID
	At       time.Time
}

type Delivery struct {
	Type        string
	Recipients  []uuid.UUID
	ClassroomID *uuid.UUID
	ToClassroom bool
	Exclude     []uuid.UUID
	Params      map[string]string
	Key         string
	System      bool
}

type Resolver func(ctx context.Context, entityID uuid.UUID, now time.Time) (Delivery, bool, error)

type Notification struct {
	ID          uuid.UUID
	UserID      uuid.UUID
	Type        string
	EntityID    uuid.UUID
	ClassroomID *uuid.UUID
	Params      map[string]string
	ReadAt      *time.Time
	CreatedAt   time.Time
}

func (n Notification) params() map[string]any {
	out := make(map[string]any, len(n.Params))
	for key, value := range n.Params {
		out[key] = value
	}
	return out
}

func (n Notification) Title() string {
	return i18n.T(messagePrefix+n.Type+".title", n.params())
}

func (n Notification) Body() string {
	return i18n.T(messagePrefix+n.Type+".body", n.params())
}

func (n Notification) Link() string {
	return linkPrefix + n.ID.String()
}

type Subscription struct {
	ID        uuid.UUID
	Endpoint  string
	UserAgent string
	CreatedAt time.Time
}

type Preferences struct {
	Available   []string
	Muted       []string
	PushEnabled bool
	PublicKey   string
}

type Signal struct {
	ID   uuid.UUID `json:"id"`
	Type string    `json:"type"`
}
