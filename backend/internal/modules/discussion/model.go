package discussion

import (
	"time"

	"github.com/google/uuid"

	"pjj/internal/modules/classroom"
	"pjj/internal/platform/access"
)

type Author struct {
	ID       uuid.UUID
	FullName string
	Role     string
}

type Permissions struct {
	CanPin    bool
	CanDelete bool
}

func permissionsFor(actor access.Actor, membership classroom.Membership, authorID uuid.UUID) Permissions {
	manage := membership.CanManage()
	return Permissions{CanPin: manage, CanDelete: manage || authorID == actor.UserID}
}

type Thread struct {
	ID             uuid.UUID
	ClassroomID    uuid.UUID
	Title          string
	Body           string
	Pinned         bool
	Author         Author
	PostCount      int
	LastActivityAt time.Time
	CreatedAt      time.Time
	Permissions
}

type Post struct {
	ID        uuid.UUID
	ThreadID  uuid.UUID
	Body      string
	Pinned    bool
	Author    Author
	CreatedAt time.Time
	Permissions
}

type ThreadInput struct {
	Title string
	Body  string
}
