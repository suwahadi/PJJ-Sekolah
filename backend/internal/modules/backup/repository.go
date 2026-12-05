package backup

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

func toBackups(rows []query.Backup) []Backup {
	out := make([]Backup, len(rows))
	for i, row := range rows {
		out[i] = Backup(row)
	}
	return out
}

func one(row query.Backup, err error) (Backup, error) {
	if err != nil {
		return Backup{}, database.MapError(err)
	}
	return Backup(row), nil
}

func optional(row query.Backup, err error) (*Backup, error) {
	if database.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	b := Backup(row)
	return &b, nil
}

func (r *Repository) Insert(ctx context.Context, kind string, includeFiles bool, scheduledFor *time.Time, requestedBy *uuid.UUID, now time.Time) (Backup, error) {
	return one(r.db.Q(ctx).InsertBackup(ctx, query.InsertBackupParams{
		Kind: kind, IncludeFiles: includeFiles, ScheduledFor: scheduledFor, RequestedBy: requestedBy, CreatedAt: now,
	}))
}

func (r *Repository) Get(ctx context.Context, id uuid.UUID) (Backup, error) {
	return one(r.db.Q(ctx).GetBackup(ctx, id))
}

func (r *Repository) List(ctx context.Context, page database.Page) ([]Backup, error) {
	rows, err := r.db.Q(ctx).ListBackups(ctx, query.ListBackupsParams{After: page.After, RowLimit: page.FetchLimit()})
	return toBackups(rows), err
}

func (r *Repository) Start(ctx context.Context, id uuid.UUID, now time.Time) (Backup, error) {
	return one(r.db.Q(ctx).StartBackup(ctx, query.StartBackupParams{ID: id, StartedAt: &now}))
}

type finished struct {
	FileName      string
	Size          int64
	Checksum      string
	Objects       int32
	SchemaVersion int64
	AppVersion    string
}

func (r *Repository) Finish(ctx context.Context, id uuid.UUID, f finished, now time.Time) (Backup, error) {
	return one(r.db.Q(ctx).FinishBackup(ctx, query.FinishBackupParams{
		ID: id, FileName: &f.FileName, SizeBytes: &f.Size, Checksum: &f.Checksum, ObjectCount: &f.Objects,
		SchemaVersion: &f.SchemaVersion, AppVersion: &f.AppVersion, FinishedAt: &now,
	}))
}

func (r *Repository) Fail(ctx context.Context, id uuid.UUID, code string, now time.Time) error {
	return r.db.Q(ctx).FailBackup(ctx, query.FailBackupParams{ID: id, ErrorCode: &code, FinishedAt: &now})
}

func (r *Repository) MarkDownloaded(ctx context.Context, id uuid.UUID, now time.Time) error {
	return r.db.Q(ctx).MarkBackupDownloaded(ctx, query.MarkBackupDownloadedParams{ID: id, DownloadedAt: &now})
}

func (r *Repository) Expired(ctx context.Context, keep int) ([]Backup, error) {
	rows, err := r.db.Q(ctx).ExpiredBackups(ctx, int32(keep))
	return toBackups(rows), err
}

func (r *Repository) FailStale(ctx context.Context, code string, before, now time.Time) (int64, error) {
	return r.db.Q(ctx).FailStaleBackups(ctx, query.FailStaleBackupsParams{ErrorCode: code, Now: now, Before: before})
}

func (r *Repository) RunningIDs(ctx context.Context) ([]uuid.UUID, error) {
	return r.db.Q(ctx).RunningBackupIDs(ctx)
}

func (r *Repository) DeleteFailedBefore(ctx context.Context, before time.Time) (int64, error) {
	return r.db.Q(ctx).DeleteFailedBackupsBefore(ctx, before)
}

func (r *Repository) Delete(ctx context.Context, id uuid.UUID) error {
	return r.db.Q(ctx).DeleteBackup(ctx, id)
}

func (r *Repository) Latest(ctx context.Context) (*Backup, error) {
	return optional(r.db.Q(ctx).LatestBackup(ctx))
}

func (r *Repository) LatestSucceeded(ctx context.Context) (*Backup, error) {
	return optional(r.db.Q(ctx).LatestSucceededBackup(ctx))
}

func (r *Repository) LastDownload(ctx context.Context) (*time.Time, error) {
	at, err := r.db.Q(ctx).LastBackupDownload(ctx)
	if database.IsNotFound(err) {
		return nil, nil
	}
	return at, err
}

func (r *Repository) FirstSucceededAt(ctx context.Context) (*time.Time, error) {
	at, err := r.db.Q(ctx).FirstSucceededBackupAt(ctx)
	if database.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &at, nil
}

func (r *Repository) Busy(ctx context.Context) (bool, error) {
	return r.db.Q(ctx).ActiveBackupWork(ctx)
}

func (r *Repository) RequestRestore(ctx context.Context, id, actorID uuid.UUID, now time.Time) (Backup, error) {
	return one(r.db.Q(ctx).RequestRestore(ctx, query.RequestRestoreParams{ID: id, RestoreRequestedBy: &actorID, RestoreRequestedAt: &now}))
}

func (r *Repository) SetRestore(ctx context.Context, id uuid.UUID, status string, code *string, finishedAt *time.Time) error {
	return r.db.Q(ctx).SetRestoreStatus(ctx, query.SetRestoreStatusParams{
		ID: id, RestoreStatus: &status, RestoreError: code, RestoreFinishedAt: finishedAt,
	})
}

func (r *Repository) All(ctx context.Context) ([]Backup, error) {
	rows, err := r.db.Q(ctx).AllBackups(ctx)
	return toBackups(rows), err
}

func (r *Repository) Replace(ctx context.Context, rows []Backup) error {
	return r.db.InTx(ctx, func(ctx context.Context) error {
		q := r.db.Q(ctx)
		if err := q.DeleteAllBackups(ctx); err != nil {
			return err
		}
		for _, b := range rows {
			if err := q.InsertBackupRow(ctx, query.InsertBackupRowParams{
				ID: b.ID, Kind: b.Kind, Status: b.Status, IncludeFiles: b.IncludeFiles, ScheduledFor: b.ScheduledFor,
				FileName: b.FileName, SizeBytes: b.SizeBytes, Checksum: b.Checksum, ObjectCount: b.ObjectCount,
				SchemaVersion: b.SchemaVersion, AppVersion: b.AppVersion, ErrorCode: b.ErrorCode, CreatedAt: b.CreatedAt,
				StartedAt: b.StartedAt, FinishedAt: b.FinishedAt, DownloadedAt: b.DownloadedAt, RestoreStatus: b.RestoreStatus,
				RestoreRequestedAt: b.RestoreRequestedAt, RestoreFinishedAt: b.RestoreFinishedAt, RestoreError: b.RestoreError,
				RequestedBy: b.RequestedBy, RestoreRequestedBy: b.RestoreRequestedBy,
			}); err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *Repository) RunningAttempts(ctx context.Context) (int64, error) {
	return r.db.Q(ctx).RunningAttempts(ctx)
}

func (r *Repository) DatabaseSize(ctx context.Context) (int64, error) {
	return r.db.Q(ctx).DatabaseSize(ctx)
}
