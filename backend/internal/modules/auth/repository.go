package auth

import (
	"context"
	"time"

	"github.com/google/uuid"

	"pjj/internal/platform/database"
	"pjj/internal/platform/database/query"
)

type Repository struct {
	db *database.DB
}

func NewRepository(db *database.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) FindByLogin(ctx context.Context, identifier string) (User, error) {
	row, err := r.db.Q(ctx).FindUserByLogin(ctx, identifier)
	if err != nil {
		return User{}, database.MapError(err)
	}
	return userFromRow(row), nil
}

func (r *Repository) UserByID(ctx context.Context, id uuid.UUID) (User, error) {
	row, err := r.db.Q(ctx).GetUserByID(ctx, id)
	if err != nil {
		return User{}, database.MapError(err)
	}
	return userFromRow(row), nil
}

func (r *Repository) UpdatePassword(ctx context.Context, userID uuid.UUID, hash string, mustChange bool, sealedInitial *string, at time.Time) error {
	return r.db.Q(ctx).UpdateUserPassword(ctx, query.UpdateUserPasswordParams{
		ID: userID, PasswordHash: hash, MustChangePassword: mustChange, InitialPassword: sealedInitial, UpdatedAt: at,
	})
}

func (r *Repository) Rehash(ctx context.Context, userID uuid.UUID, hash string) error {
	return r.db.Q(ctx).RehashUserPassword(ctx, query.RehashUserPasswordParams{ID: userID, PasswordHash: hash})
}

func (r *Repository) TouchLogin(ctx context.Context, userID uuid.UUID, at time.Time) error {
	return r.db.Q(ctx).TouchUserLogin(ctx, query.TouchUserLoginParams{ID: userID, LastLoginAt: &at})
}

func (r *Repository) CreateSession(ctx context.Context, params query.CreateSessionParams) (query.Session, error) {
	return r.db.Q(ctx).CreateSession(ctx, params)
}

func (r *Repository) SessionByHash(ctx context.Context, hash []byte) (query.Session, error) {
	row, err := r.db.Q(ctx).GetSessionByTokenHash(ctx, hash)
	return row, database.MapError(err)
}

func (r *Repository) SessionByID(ctx context.Context, id uuid.UUID) (query.Session, error) {
	row, err := r.db.Q(ctx).GetSessionByID(ctx, id)
	return row, database.MapError(err)
}

func (r *Repository) TouchSession(ctx context.Context, id uuid.UUID, at time.Time) (bool, error) {
	rows, err := r.db.Q(ctx).TouchSession(ctx, query.TouchSessionParams{ID: id, LastSeenAt: at})
	return rows > 0, database.MapError(err)
}

func (r *Repository) ActiveSessions(ctx context.Context, userID uuid.UUID, now time.Time) ([]query.Session, error) {
	return r.db.Q(ctx).ListActiveSessions(ctx, query.ListActiveSessionsParams{UserID: userID, Now: now})
}

func (r *Repository) RevokeSession(ctx context.Context, id uuid.UUID, at time.Time) ([]byte, error) {
	hash, err := r.db.Q(ctx).RevokeSession(ctx, query.RevokeSessionParams{ID: id, RevokedAt: &at})
	if database.IsNotFound(err) {
		return nil, nil
	}
	return hash, err
}

func (r *Repository) RevokeUserSessions(ctx context.Context, userID uuid.UUID, keep *uuid.UUID, at time.Time) ([][]byte, error) {
	return r.db.Q(ctx).RevokeUserSessions(ctx, query.RevokeUserSessionsParams{UserID: userID, KeepID: keep, RevokedAt: &at})
}

func (r *Repository) DeleteExpiredSessions(ctx context.Context, before time.Time) (int64, error) {
	return r.db.Q(ctx).DeleteExpiredSessions(ctx, before)
}
