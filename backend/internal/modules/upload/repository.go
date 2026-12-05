package upload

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

func (r *Repository) Create(ctx context.Context, params query.CreateFileParams) (File, error) {
	row, err := r.db.Q(ctx).CreateFile(ctx, params)
	if err != nil {
		return File{}, err
	}
	return FromRow(row), nil
}

func (r *Repository) Get(ctx context.Context, id uuid.UUID) (File, error) {
	row, err := r.db.Q(ctx).GetFile(ctx, id)
	if err != nil {
		return File{}, database.MapError(err)
	}
	return FromRow(row), nil
}

func (r *Repository) ByIDs(ctx context.Context, ids []uuid.UUID) ([]File, error) {
	rows, err := r.db.Q(ctx).ListFilesByIDs(ctx, ids)
	if err != nil {
		return nil, err
	}
	out := make([]File, len(rows))
	for i, row := range rows {
		out[i] = FromRow(row)
	}
	return out, nil
}

func (r *Repository) MarkAttached(ctx context.Context, ids []uuid.UUID, at time.Time) (int64, error) {
	return r.db.Q(ctx).MarkFilesAttached(ctx, query.MarkFilesAttachedParams{AttachedAt: at, Ids: ids})
}

func (r *Repository) CountPending(ctx context.Context, owner uuid.UUID, since time.Time) (int64, error) {
	return r.db.Q(ctx).CountPendingFiles(ctx, query.CountPendingFilesParams{OwnerID: owner, Since: since})
}

func (r *Repository) MarkOrphansPurging(ctx context.Context, now, before time.Time, batch int32) ([]File, error) {
	rows, err := r.db.Q(ctx).MarkOrphanFilesPurging(ctx, query.MarkOrphanFilesPurgingParams{Now: now, Before: before, Batch: batch})
	return filesFrom(rows), err
}

func (r *Repository) MarkDetachedPurging(ctx context.Context, now, before time.Time, settingKeys []string, batch int32) ([]File, error) {
	rows, err := r.db.Q(ctx).MarkDetachedFilesPurging(ctx, query.MarkDetachedFilesPurgingParams{
		Now: now, Before: before, FileSettingKeys: settingKeys, Batch: batch,
	})
	return filesFrom(rows), err
}

func (r *Repository) StalePurging(ctx context.Context, before time.Time, limit int32) ([]File, error) {
	rows, err := r.db.Q(ctx).ListStalePurgingFiles(ctx, query.ListStalePurgingFilesParams{PurgingAt: &before, Limit: limit})
	return filesFrom(rows), err
}

func (r *Repository) DeletePurging(ctx context.Context, id uuid.UUID) (int64, error) {
	return r.db.Q(ctx).DeletePurgingFile(ctx, id)
}

func filesFrom(rows []query.File) []File {
	out := make([]File, len(rows))
	for i, row := range rows {
		out[i] = FromRow(row)
	}
	return out
}
