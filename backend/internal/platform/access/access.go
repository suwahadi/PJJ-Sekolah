package access

import (
	"context"
	"slices"

	"github.com/google/uuid"
)

type Role string

const (
	RoleAdmin   Role = "admin"
	RoleTeacher Role = "teacher"
	RoleStudent Role = "student"
)

func (r Role) Valid() bool {
	return r == RoleAdmin || r == RoleTeacher || r == RoleStudent
}

type Actor struct {
	UserID             uuid.UUID
	Role               Role
	SessionID          uuid.UUID
	FullName           string
	MustChangePassword bool
	IP                 string
	UserAgent          string
}

func (a Actor) IsAdmin() bool   { return a.Role == RoleAdmin }
func (a Actor) IsTeacher() bool { return a.Role == RoleTeacher }
func (a Actor) IsStudent() bool { return a.Role == RoleStudent }

func (a Actor) HasRole(roles ...Role) bool {
	return len(roles) == 0 || slices.Contains(roles, a.Role)
}

func System() Actor {
	return Actor{Role: "system", IP: "internal", UserAgent: "worker"}
}

type actorKey struct{}

func WithActor(ctx context.Context, actor Actor) context.Context {
	return context.WithValue(ctx, actorKey{}, actor)
}

func ActorFrom(ctx context.Context) (Actor, bool) {
	actor, ok := ctx.Value(actorKey{}).(Actor)
	return actor, ok
}
