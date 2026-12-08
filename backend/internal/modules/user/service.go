package user

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"github.com/riverqueue/river"

	"pjj/internal/modules/audit"
	"pjj/internal/modules/setting"
	"pjj/internal/platform/access"
	"pjj/internal/platform/clock"
	"pjj/internal/platform/config"
	"pjj/internal/platform/crypto"
	"pjj/internal/platform/database"
	"pjj/internal/platform/fault"
)

type Credentials interface {
	HashPassword(ctx context.Context, plain string) (string, error)
	RevokeAllForUser(ctx context.Context, userID uuid.UUID, keep *uuid.UUID) error
	ResetToTemporary(ctx context.Context, actor access.Actor, userID uuid.UUID) (string, error)
}

type Academic interface {
	ActiveYearID(ctx context.Context) (uuid.UUID, error)
	ClassYearID(ctx context.Context, classID uuid.UUID) (uuid.UUID, error)
	FindClassID(ctx context.Context, yearID uuid.UUID, name string) (uuid.UUID, error)
	EnrollStudent(ctx context.Context, actor access.Actor, studentID, classID uuid.UUID) error
	HomeroomClassID(ctx context.Context, teacherID uuid.UUID) (*uuid.UUID, error)
}

type Settings interface {
	Int(ctx context.Context, key string) int
}

type Sealer interface {
	SealCredential(plaintext string) (string, error)
	OpenCredential(encoded string) (string, error)
}

type Auditor interface {
	Record(ctx context.Context, entry audit.Entry) error
}

type Enqueuer interface {
	Enqueue(ctx context.Context, args river.JobArgs, opts *river.InsertOpts) error
}

type Deps struct {
	Repo        *Repository
	DB          *database.DB
	Credentials Credentials
	Academic    Academic
	Settings    Settings
	Sealer      Sealer
	Audit       Auditor
	Jobs        Enqueuer
	Clock       clock.Clock
}

type Service struct {
	repo        *Repository
	db          *database.DB
	credentials Credentials
	academic    Academic
	settings    Settings
	sealer      Sealer
	audit       Auditor
	jobs        Enqueuer
	clock       clock.Clock
}

func NewService(d Deps) *Service {
	return &Service{
		repo: d.Repo, db: d.DB, credentials: d.Credentials, academic: d.Academic, settings: d.Settings,
		sealer: d.Sealer, audit: d.Audit, jobs: d.Jobs, clock: d.Clock,
	}
}

func (s *Service) CreateAdmin(ctx context.Context, username, fullName string) (User, string, error) {
	username, fullName = strings.TrimSpace(username), strings.TrimSpace(fullName)
	var fields fault.Fields
	fields.Text("username", username, true, config.MaxIdentifierLen)
	fields.Text("full_name", fullName, true, config.MaxNameLen)
	if err := fields.Err(); err != nil {
		return User{}, "", err
	}
	password, hash, _, err := s.newPassword(ctx)
	if err != nil {
		return User{}, "", err
	}
	created, err := s.repo.Create(ctx, NewAccount{Role: access.RoleAdmin, Username: &username, FullName: fullName}, hash, true, nil)
	if err != nil {
		return User{}, "", err
	}
	return created, password, nil
}

func (s *Service) passwordLength(ctx context.Context) int {
	return max(config.TemporaryPasswordLen, s.settings.Int(ctx, setting.KeyPasswordMinLength))
}

func (s *Service) newPassword(ctx context.Context) (string, string, *string, error) {
	password, err := crypto.ReadablePassword(s.passwordLength(ctx))
	if err != nil {
		return "", "", nil, err
	}
	hash, err := s.credentials.HashPassword(ctx, password)
	if err != nil {
		return "", "", nil, err
	}
	sealed, err := s.sealer.SealCredential(password)
	if err != nil {
		return "", "", nil, err
	}
	return password, hash, &sealed, nil
}

func (s *Service) Credentials(ctx context.Context, classID uuid.UUID) ([]Credential, error) {
	rows, err := s.repo.ClassCredentials(ctx, classID)
	if err != nil {
		return nil, err
	}
	out := make([]Credential, len(rows))
	for i, row := range rows {
		out[i] = Credential{ID: row.ID, FullName: row.FullName, NISN: row.Nisn}
		if !row.MustChangePassword || row.InitialPassword == nil {
			continue
		}
		password, err := s.sealer.OpenCredential(*row.InitialPassword)
		if err != nil {
			return nil, err
		}
		out[i].InitialPassword = &password
	}
	return out, nil
}

func (s *Service) ActiveIDs(ctx context.Context, roles ...access.Role) ([]uuid.UUID, error) {
	return s.repo.ActiveIDs(ctx, roles)
}

func (s *Service) IsActiveTeacher(ctx context.Context, id uuid.UUID) (bool, error) {
	return s.repo.IsActiveWithRole(ctx, id, access.RoleTeacher)
}

func (s *Service) IsActiveStudent(ctx context.Context, id uuid.UUID) (bool, error) {
	return s.repo.IsActiveWithRole(ctx, id, access.RoleStudent)
}

func (s *Service) activeYear(ctx context.Context) *uuid.UUID {
	yearID, err := s.academic.ActiveYearID(ctx)
	if err != nil {
		return nil
	}
	return &yearID
}

func normalizeProfile(role access.Role, in *ProfileInput) (*string, error) {
	in.Identifier = strings.TrimSpace(in.Identifier)
	in.FullName = strings.TrimSpace(in.FullName)
	in.Email = strings.TrimSpace(in.Email)
	field := identifierField(role)
	var fields fault.Fields
	fields.Text(field, in.Identifier, true, config.MaxIdentifierLen)
	if in.Identifier != "" && !identifierPattern.MatchString(in.Identifier) {
		fields.Add(field, codeIdentifierFormat)
	}
	fields.Text("full_name", in.FullName, true, config.MaxNameLen)
	in.Gender = strings.TrimSpace(in.Gender)
	switch {
	case in.Gender == "":
		fields.Add(fieldGender, fault.CodeRequired)
	case !validGender(in.Gender):
		fields.Add(fieldGender, fault.CodeInvalidValue)
	}
	in.Phone = strings.TrimSpace(in.Phone)
	if in.Phone != "" && !validPhone(in.Phone) {
		fields.Add(fieldPhone, codePhoneFormat)
	}
	fields.Text("email", in.Email, false, config.MaxEmailLen)
	if in.Email != "" && !emailPattern.MatchString(in.Email) {
		fields.Add("email", codeEmailFormat)
	}
	if err := fields.Err(); err != nil {
		return nil, err
	}
	if in.Email == "" {
		return nil, nil
	}
	email := strings.ToLower(in.Email)
	return &email, nil
}

func accountFor(role access.Role, in ProfileInput, email *string) NewAccount {
	identifier := in.Identifier
	gender := in.Gender
	account := NewAccount{Role: role, FullName: in.FullName, Gender: &gender, Email: email}
	if in.Phone != "" {
		phone := in.Phone
		account.Phone = &phone
	}
	if role == access.RoleStudent {
		account.NISN = &identifier
	} else {
		account.NIP = &identifier
	}
	return account
}

func (s *Service) Create(ctx context.Context, actor access.Actor, role access.Role, in ProfileInput) (Created, error) {
	email, err := normalizeProfile(role, &in)
	if err != nil {
		return Created{}, err
	}
	if role == access.RoleStudent && in.ClassID != nil {
		if _, err := s.academic.ClassYearID(ctx, *in.ClassID); err != nil {
			return Created{}, fault.New(fault.Invalid, fault.CodeValidation).WithField("class_id", fault.CodeInvalidValue)
		}
	}
	password, hash, sealed, err := s.newPassword(ctx)
	if err != nil {
		return Created{}, err
	}
	var created User
	err = s.db.InTx(ctx, func(ctx context.Context) error {
		created, err = s.repo.Create(ctx, accountFor(role, in, email), hash, true, sealed)
		if err != nil {
			return err
		}
		if role == access.RoleStudent && in.ClassID != nil {
			if err := s.academic.EnrollStudent(ctx, actor, created.ID, *in.ClassID); err != nil {
				return err
			}
		}
		return s.audit.Record(ctx, audit.Entry{
			Actor: actor, Action: auditActionCreate, Entity: auditEntityUser, EntityID: created.ID.String(),
			After: created.auditView(),
		})
	})
	if err != nil {
		return Created{}, err
	}
	found, err := s.Get(ctx, role, created.ID)
	if err != nil {
		return Created{}, err
	}
	return Created{User: found, InitialPassword: password}, nil
}

func (s *Service) Get(ctx context.Context, role access.Role, id uuid.UUID) (User, error) {
	found, err := s.repo.Get(ctx, id, s.activeYear(ctx))
	if err != nil {
		return User{}, err
	}
	if found.Role != role {
		return User{}, fault.ErrNotFound
	}
	return found, nil
}

func (s *Service) List(ctx context.Context, role access.Role, filter Filter, page database.Page) ([]User, error) {
	return s.repo.List(ctx, role, s.activeYear(ctx), filter, page)
}

func (s *Service) Update(ctx context.Context, actor access.Actor, role access.Role, id uuid.UUID, in ProfileInput) (User, error) {
	current, err := s.Get(ctx, role, id)
	if err != nil {
		return User{}, err
	}
	email, err := normalizeProfile(role, &in)
	if err != nil {
		return User{}, err
	}
	account := accountFor(role, in, email)
	err = s.db.InTx(ctx, func(ctx context.Context) error {
		if err := s.repo.UpdateProfile(ctx, id, account, s.clock.Now()); err != nil {
			return err
		}
		after := current
		after.NISN, after.NIP, after.FullName, after.Gender, after.Email, after.Phone = account.NISN, account.NIP, account.FullName, account.Gender, account.Email, account.Phone
		return s.audit.Record(ctx, audit.Entry{
			Actor: actor, Action: auditActionUpdate, Entity: auditEntityUser, EntityID: id.String(),
			Before: current.auditView(), After: after.auditView(),
		})
	})
	if err != nil {
		return User{}, err
	}
	return s.Get(ctx, role, id)
}

func (s *Service) SetActive(ctx context.Context, actor access.Actor, role access.Role, id uuid.UUID, active bool) (User, error) {
	current, err := s.Get(ctx, role, id)
	if err != nil {
		return User{}, err
	}
	if current.IsActive == active {
		return current, nil
	}
	action := auditActionActivate
	if !active {
		action = auditActionDeactive
	}
	err = s.db.InTx(ctx, func(ctx context.Context) error {
		if err := s.repo.SetActive(ctx, id, active, s.clock.Now()); err != nil {
			return err
		}
		if !active {
			if err := s.credentials.RevokeAllForUser(ctx, id, nil); err != nil {
				return err
			}
		}
		return s.audit.Record(ctx, audit.Entry{
			Actor: actor, Action: action, Entity: auditEntityUser, EntityID: id.String(),
			Before: map[string]any{"is_active": current.IsActive}, After: map[string]any{"is_active": active},
		})
	})
	if err != nil {
		return User{}, err
	}
	return s.Get(ctx, role, id)
}

func (s *Service) MoveStudent(ctx context.Context, actor access.Actor, id, classID uuid.UUID) (User, error) {
	if _, err := s.Get(ctx, access.RoleStudent, id); err != nil {
		return User{}, err
	}
	if err := s.academic.EnrollStudent(ctx, actor, id, classID); err != nil {
		return User{}, err
	}
	return s.Get(ctx, access.RoleStudent, id)
}

func (s *Service) ResetPassword(ctx context.Context, actor access.Actor, id uuid.UUID) (string, error) {
	found, err := s.repo.Get(ctx, id, nil)
	if err != nil {
		return "", err
	}
	if found.Role == access.RoleAdmin {
		return "", fault.ErrNotFound
	}
	return s.credentials.ResetToTemporary(ctx, actor, id)
}

func (s *Service) homeroomClass(ctx context.Context, actor access.Actor) (uuid.UUID, error) {
	classID, err := s.academic.HomeroomClassID(ctx, actor.UserID)
	if err != nil {
		return uuid.Nil, err
	}
	if classID == nil {
		return uuid.Nil, errNotHomeroom
	}
	return *classID, nil
}

func (s *Service) HomeroomStudents(ctx context.Context, actor access.Actor, filter Filter, page database.Page) ([]User, error) {
	classID, err := s.homeroomClass(ctx, actor)
	if err != nil {
		return nil, err
	}
	filter.ClassID = &classID
	return s.List(ctx, access.RoleStudent, filter, page)
}

func (s *Service) HomeroomResetPassword(ctx context.Context, actor access.Actor, studentID uuid.UUID) (string, error) {
	classID, err := s.homeroomClass(ctx, actor)
	if err != nil {
		return "", err
	}
	student, err := s.Get(ctx, access.RoleStudent, studentID)
	if err != nil {
		return "", err
	}
	if student.ClassID == nil || *student.ClassID != classID {
		return "", fault.ErrNotFound
	}
	return s.credentials.ResetToTemporary(ctx, actor, studentID)
}
