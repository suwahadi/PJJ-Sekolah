package user

import (
	"context"

	"pjj/internal/platform/database"
	"pjj/internal/platform/database/query"
)

type Repository struct {
	db *database.DB
}

func NewRepository(db *database.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(ctx context.Context, account NewAccount, passwordHash string, mustChange bool) (User, error) {
	row, err := r.db.Q(ctx).CreateUser(ctx, query.CreateUserParams{
		Role: query.UserRole(account.Role), Username: account.Username, Nisn: account.NISN, Nip: account.NIP,
		FullName: account.FullName, Email: account.Email, PasswordHash: passwordHash, MustChangePassword: mustChange,
	})
	if err != nil {
		if _, unique := database.UniqueConstraint(err); unique {
			return User{}, errIdentifierTaken
		}
		return User{}, err
	}
	return fromRow(row), nil
}

func (r *Repository) CountAdmins(ctx context.Context) (int64, error) {
	return r.db.Q(ctx).CountAdmins(ctx)
}
