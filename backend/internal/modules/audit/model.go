package audit

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"

	"pjj/internal/platform/access"
)

type Entry struct {
	Actor    access.Actor
	Action   string
	Entity   string
	EntityID string
	Before   any
	After    any
	Reason   string
}

type Log struct {
	ID        uuid.UUID
	CreatedAt time.Time
	ActorID   *uuid.UUID
	ActorName *string
	ActorRole string
	Action    string
	Entity    string
	EntityID  string
	Before    json.RawMessage
	After     json.RawMessage
	Reason    *string
	IP        string
	UserAgent string
}

type Filter struct {
	ActorID  *uuid.UUID
	Entity   *string
	EntityID *string
	Action   *string
	From     *time.Time
	To       *time.Time
}
