package audit

import (
	"context"
	"time"

	"pjj/internal/platform/database"
	"pjj/internal/platform/database/query"
)

type Repository struct {
	db *database.DB
}

func NewRepository(db *database.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Insert(ctx context.Context, params query.InsertAuditLogParams) error {
	return r.db.Q(ctx).InsertAuditLog(ctx, params)
}

func (r *Repository) List(ctx context.Context, filter Filter, page database.Page) ([]Log, error) {
	rows, err := r.db.Q(ctx).ListAuditLogs(ctx, query.ListAuditLogsParams{
		ActorID:  filter.ActorID,
		Entity:   filter.Entity,
		EntityID: filter.EntityID,
		Action:   filter.Action,
		FromTime: filter.From,
		ToTime:   filter.To,
		Cursor:   page.After,
		RowLimit: page.FetchLimit(),
	})
	if err != nil {
		return nil, err
	}
	logs := make([]Log, len(rows))
	for i, row := range rows {
		logs[i] = Log{
			ID: row.ID, CreatedAt: row.CreatedAt, ActorID: row.ActorID, ActorName: row.ActorName, ActorRole: row.ActorRole,
			Action: row.Action, Entity: row.Entity, EntityID: row.EntityID, Before: row.Before,
			After: row.After, Reason: row.Reason, IP: row.Ip, UserAgent: row.UserAgent,
		}
	}
	return logs, nil
}

func (r *Repository) EnsurePartition(ctx context.Context, monthStart time.Time) error {
	return r.db.Q(ctx).EnsureAuditPartition(ctx, monthStart)
}

func (r *Repository) DropPartitionsBefore(ctx context.Context, cutoff time.Time) (int64, error) {
	return r.db.Q(ctx).DropAuditPartitionsBefore(ctx, cutoff)
}

func (r *Repository) DeleteBefore(ctx context.Context, cutoff time.Time) (int64, error) {
	return r.db.Q(ctx).DeleteAuditLogsBefore(ctx, cutoff)
}
