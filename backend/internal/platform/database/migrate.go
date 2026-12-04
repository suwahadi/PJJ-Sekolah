package database

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
	"github.com/riverqueue/river/rivermigrate"

	"pjj/db"
)

func newGooseProvider(d *DB) (*goose.Provider, error) {
	sqlDB := stdlib.OpenDBFromPool(d.pool)
	return goose.NewProvider(goose.DialectPostgres, sqlDB, db.Migrations())
}

func (d *DB) MigrateUp(ctx context.Context, logger *slog.Logger) error {
	migrator, err := rivermigrate.New(riverpgxv5.New(d.pool), nil)
	if err != nil {
		return fmt.Errorf("river migrator: %w", err)
	}
	if _, err := migrator.Migrate(ctx, rivermigrate.DirectionUp, nil); err != nil {
		return fmt.Errorf("river migrate: %w", err)
	}
	provider, err := newGooseProvider(d)
	if err != nil {
		return fmt.Errorf("goose provider: %w", err)
	}
	results, err := provider.Up(ctx)
	if err != nil {
		return fmt.Errorf("goose up: %w", err)
	}
	for _, result := range results {
		logger.Info("migration applied", "version", result.Source.Version, "duration", result.Duration)
	}
	return nil
}

func (d *DB) MigrateDown(ctx context.Context, logger *slog.Logger) error {
	provider, err := newGooseProvider(d)
	if err != nil {
		return fmt.Errorf("goose provider: %w", err)
	}
	result, err := provider.Down(ctx)
	if err != nil {
		return fmt.Errorf("goose down: %w", err)
	}
	if result != nil {
		logger.Info("migration reverted", "version", result.Source.Version)
	}
	return nil
}

func (d *DB) SchemaVersion(ctx context.Context) (int64, error) {
	provider, err := newGooseProvider(d)
	if err != nil {
		return 0, err
	}
	return provider.GetDBVersion(ctx)
}

func (d *DB) MigrationStatus(ctx context.Context, logger *slog.Logger) error {
	provider, err := newGooseProvider(d)
	if err != nil {
		return err
	}
	statuses, err := provider.Status(ctx)
	if err != nil {
		return err
	}
	for _, status := range statuses {
		logger.Info("migration", "version", status.Source.Version, "state", string(status.State))
	}
	return nil
}
