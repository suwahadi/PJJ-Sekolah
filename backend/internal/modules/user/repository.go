package user

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"

	"pjj/internal/platform/access"
	"pjj/internal/platform/database"
	"pjj/internal/platform/database/query"
	"pjj/internal/platform/fault"
)

type Repository struct {
	db *database.DB
}

func NewRepository(db *database.DB) *Repository {
	return &Repository{db: db}
}

func mapIdentifier(err error) error {
	if _, unique := database.UniqueConstraint(err); unique {
		return errIdentifierTaken
	}
	return database.MapError(err)
}

func (r *Repository) Create(ctx context.Context, account NewAccount, passwordHash string, mustChange bool, sealedInitial *string) (User, error) {
	row, err := r.db.Q(ctx).CreateUser(ctx, query.CreateUserParams{
		Role: query.UserRole(account.Role), Username: account.Username, Nisn: account.NISN, Nip: account.NIP,
		FullName: account.FullName, Gender: account.Gender, Email: account.Email, Phone: account.Phone, PasswordHash: passwordHash, MustChangePassword: mustChange,
		InitialPassword: sealedInitial,
	})
	if err != nil {
		return User{}, mapIdentifier(err)
	}
	return fromRow(row), nil
}

func (r *Repository) CountAdmins(ctx context.Context) (int64, error) {
	return r.db.Q(ctx).CountAdmins(ctx)
}

func (r *Repository) List(ctx context.Context, role access.Role, yearID *uuid.UUID, filter Filter, page database.Page) ([]User, error) {
	rows, err := r.db.Q(ctx).ListUsers(ctx, query.ListUsersParams{
		AcademicYearID: yearID, Role: query.UserRole(role), Search: filter.Search, IsActive: filter.IsActive, Gender: filter.Gender,
		ClassID: filter.ClassID, After: page.After, RowLimit: page.FetchLimit(),
	})
	if err != nil {
		return nil, err
	}
	out := make([]User, len(rows))
	for i, row := range rows {
		out[i] = fromListRow(row)
	}
	return out, nil
}

func (r *Repository) Get(ctx context.Context, id uuid.UUID, yearID *uuid.UUID) (User, error) {
	row, err := r.db.Q(ctx).GetUserWithClass(ctx, query.GetUserWithClassParams{ID: id, AcademicYearID: yearID})
	if err != nil {
		return User{}, database.MapError(err)
	}
	return fromListRow(query.ListUsersRow(row)), nil
}

func (r *Repository) UpdateProfile(ctx context.Context, id uuid.UUID, account NewAccount, at time.Time) error {
	_, err := r.db.Q(ctx).UpdateUserProfile(ctx, query.UpdateUserProfileParams{
		ID: id, FullName: account.FullName, Nisn: account.NISN, Nip: account.NIP, Email: account.Email,
		Gender: account.Gender, Phone: account.Phone, UpdatedAt: at,
	})
	return mapIdentifier(err)
}

func (r *Repository) SetActive(ctx context.Context, id uuid.UUID, active bool, at time.Time) error {
	affected, err := r.db.Q(ctx).SetUserActive(ctx, query.SetUserActiveParams{ID: id, IsActive: active, UpdatedAt: at})
	if err != nil {
		return err
	}
	if affected == 0 {
		return fault.ErrNotFound
	}
	return nil
}

func (r *Repository) IsActiveWithRole(ctx context.Context, id uuid.UUID, role access.Role) (bool, error) {
	return r.db.Q(ctx).IsActiveUserWithRole(ctx, query.IsActiveUserWithRoleParams{ID: id, Role: query.UserRole(role)})
}

func (r *Repository) TakenIdentifiers(ctx context.Context, identifiers []string) (map[string]bool, error) {
	taken, err := r.db.Q(ctx).TakenIdentifiers(ctx, identifiers)
	if err != nil {
		return nil, err
	}
	out := make(map[string]bool, len(taken))
	for _, identifier := range taken {
		out[identifier] = true
	}
	return out, nil
}

func (r *Repository) CreateImport(ctx context.Context, entity, fileName string, total int, rows []ImportRow, problems []RowError, createdBy uuid.UUID) (ImportJob, error) {
	validJSON, err := json.Marshal(rows)
	if err != nil {
		return ImportJob{}, err
	}
	errorsJSON, err := json.Marshal(problems)
	if err != nil {
		return ImportJob{}, err
	}
	row, err := r.db.Q(ctx).CreateImportJob(ctx, query.CreateImportJobParams{
		Entity: entity, FileName: fileName, TotalRows: int32(total), ValidRows: validJSON, RowErrors: errorsJSON,
		CreatedBy: createdBy,
	})
	if err != nil {
		return ImportJob{}, err
	}
	return importFromRow(row)
}

func (r *Repository) Import(ctx context.Context, id uuid.UUID) (ImportJob, error) {
	row, err := r.db.Q(ctx).GetImportJob(ctx, id)
	if err != nil {
		return ImportJob{}, database.MapError(err)
	}
	return importFromRow(row)
}

func (r *Repository) MarkCommitting(ctx context.Context, id uuid.UUID, at time.Time) (bool, error) {
	affected, err := r.db.Q(ctx).MarkImportCommitting(ctx, query.MarkImportCommittingParams{ID: id, CommittingAt: &at})
	return affected > 0, err
}

func (r *Repository) FailStuckImports(ctx context.Context, before time.Time, code string) (int64, error) {
	return r.db.Q(ctx).FailStuckImports(ctx, query.FailStuckImportsParams{FailureCode: &code, Before: before})
}

func (r *Repository) MarkCommitted(ctx context.Context, id uuid.UUID, at time.Time) error {
	return r.db.Q(ctx).MarkImportCommitted(ctx, query.MarkImportCommittedParams{ID: id, CommittedAt: &at})
}

func (r *Repository) MarkFailed(ctx context.Context, id uuid.UUID, code string) error {
	return r.db.Q(ctx).MarkImportFailed(ctx, query.MarkImportFailedParams{ID: id, FailureCode: &code})
}

func (r *Repository) DeleteImportsBefore(ctx context.Context, before time.Time) (int64, error) {
	return r.db.Q(ctx).DeleteImportJobsBefore(ctx, before)
}

func importFromRow(row query.ImportJob) (ImportJob, error) {
	job := ImportJob{
		ID: row.ID, Entity: row.Entity, Status: row.Status, FileName: row.FileName, TotalRows: int(row.TotalRows),
		FailureCode: row.FailureCode, CreatedBy: row.CreatedBy, CreatedAt: row.CreatedAt, CommittedAt: row.CommittedAt,
	}
	if err := json.Unmarshal(row.ValidRows, &job.Rows); err != nil {
		return ImportJob{}, err
	}
	if err := json.Unmarshal(row.RowErrors, &job.Errors); err != nil {
		return ImportJob{}, err
	}
	return job, nil
}

func (r *Repository) ActiveIDs(ctx context.Context, roles []access.Role) ([]uuid.UUID, error) {
	names := make([]string, len(roles))
	for i, role := range roles {
		names[i] = string(role)
	}
	return r.db.Q(ctx).ListActiveUserIDs(ctx, names)
}

func (r *Repository) ClassCredentials(ctx context.Context, classID uuid.UUID) ([]query.ListClassCredentialsRow, error) {
	return r.db.Q(ctx).ListClassCredentials(ctx, classID)
}
