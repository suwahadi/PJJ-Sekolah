package setting

import (
	"context"
	"encoding/json"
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

func (r *Repository) All(ctx context.Context) (map[string]json.RawMessage, error) {
	rows, err := r.db.Q(ctx).ListSettings(ctx)
	if err != nil {
		return nil, err
	}
	values := make(map[string]json.RawMessage, len(rows))
	for _, row := range rows {
		values[row.Key] = row.Value
	}
	return values, nil
}

func (r *Repository) Upsert(ctx context.Context, key string, value json.RawMessage, secret bool, actor *uuid.UUID, at time.Time) error {
	return r.db.Q(ctx).UpsertSetting(ctx, query.UpsertSettingParams{
		Key: key, Value: value, IsSecret: secret, UpdatedBy: actor, UpdatedAt: at,
	})
}
