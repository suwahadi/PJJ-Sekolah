package user

import (
	"regexp"
	"time"

	"github.com/google/uuid"

	"pjj/internal/platform/access"
	"pjj/internal/platform/config"
	"pjj/internal/platform/database/query"
	"pjj/internal/platform/fault"
)

const (
	auditEntityUser      = "user"
	auditEntityImport    = "import"
	auditActionCreate    = "user.create"
	auditActionUpdate    = "user.update"
	auditActionActivate  = "user.activate"
	auditActionDeactive  = "user.deactivate"
	auditActionImport    = "user.import"
	codeIdentifierFormat = "user.identifier_invalid"
	codeEmailFormat      = "user.email_invalid"
	codePhoneFormat      = "user.phone_invalid"
	fieldPhone           = "phone"
	codeClassNotFound    = "user.class_not_found"
	codeDuplicateInFile  = "user.duplicate_in_file"
	GenderMale           = "male"
	GenderFemale         = "female"
	fieldGender          = "gender"
	GenderUnset          = "unset"
)

var (
	errIdentifierTaken = fault.New(fault.Conflict, "user.identifier_taken")
	errNotHomeroom     = fault.New(fault.Forbidden, "user.not_homeroom")
	identifierPattern  = regexp.MustCompile(`^[A-Za-z0-9.\-]+$`)
	emailPattern       = regexp.MustCompile(`^[^@\s]+@[^@\s]+\.[^@\s]+$`)
	phonePattern       = regexp.MustCompile(`^(0|62)[0-9]+$`)
)

type User struct {
	ID                 uuid.UUID
	Role               access.Role
	Username           *string
	NISN               *string
	NIP                *string
	FullName           string
	Gender             *string
	Email              *string
	Phone              *string
	MustChangePassword bool
	IsActive           bool
	LastLoginAt        *time.Time
	CreatedAt          time.Time
	ClassID            *uuid.UUID
	ClassName          *string
}

func fromRow(row query.User) User {
	return User{
		ID: row.ID, Role: access.Role(row.Role), Username: row.Username, NISN: row.Nisn, NIP: row.Nip,
		FullName: row.FullName, Gender: row.Gender, Email: row.Email, Phone: row.Phone, MustChangePassword: row.MustChangePassword,
		IsActive: row.IsActive, LastLoginAt: row.LastLoginAt, CreatedAt: row.CreatedAt,
	}
}

func fromListRow(row query.ListUsersRow) User {
	return User{
		ID: row.ID, Role: access.Role(row.Role), Username: row.Username, NISN: row.Nisn, NIP: row.Nip,
		FullName: row.FullName, Gender: row.Gender, Email: row.Email, Phone: row.Phone, MustChangePassword: row.MustChangePassword,
		IsActive: row.IsActive, LastLoginAt: row.LastLoginAt, CreatedAt: row.CreatedAt,
		ClassID: row.ClassID, ClassName: row.ClassName,
	}
}

type NewAccount struct {
	Role     access.Role
	Username *string
	NISN     *string
	NIP      *string
	FullName string
	Gender   *string
	Email    *string
	Phone    *string
}

type ProfileInput struct {
	Identifier string
	FullName   string
	Gender     string
	Email      string
	Phone      string
	ClassID    *uuid.UUID
}

type Created struct {
	User            User
	InitialPassword string
}

type Filter struct {
	Search   *string
	IsActive *bool
	Gender   *string
	ClassID  *uuid.UUID
}

func identifierField(role access.Role) string {
	if role == access.RoleStudent {
		return "nisn"
	}
	return "nip"
}

func (u User) auditView() map[string]any {
	return map[string]any{
		"full_name": u.FullName, "gender": u.Gender, "nisn": u.NISN, "nip": u.NIP, "email": u.Email, "phone": u.Phone, "is_active": u.IsActive,
	}
}

func validPhone(value string) bool {
	return len(value) >= config.MinPhoneLen && len(value) <= config.MaxPhoneLen && phonePattern.MatchString(value)
}

func validGender(value string) bool {
	return value == GenderMale || value == GenderFemale
}

type Credential struct {
	ID              uuid.UUID
	FullName        string
	NISN            *string
	InitialPassword *string
}
