package user

import (
	"time"

	"github.com/google/uuid"

	"pjj/internal/platform/access"
	"pjj/internal/platform/database/query"
	"pjj/internal/platform/fault"
)

type User struct {
	ID                 uuid.UUID
	Role               access.Role
	Username           *string
	NISN               *string
	NIP                *string
	FullName           string
	Email              *string
	MustChangePassword bool
	IsActive           bool
	LastLoginAt        *time.Time
	CreatedAt          time.Time
}

func fromRow(row query.User) User {
	return User{
		ID: row.ID, Role: access.Role(row.Role), Username: row.Username, NISN: row.Nisn, NIP: row.Nip,
		FullName: row.FullName, Email: row.Email, MustChangePassword: row.MustChangePassword,
		IsActive: row.IsActive, LastLoginAt: row.LastLoginAt, CreatedAt: row.CreatedAt,
	}
}

type NewAccount struct {
	Role     access.Role
	Username *string
	NISN     *string
	NIP      *string
	FullName string
	Email    *string
}

var errIdentifierTaken = fault.New(fault.Conflict, "user.identifier_taken")
