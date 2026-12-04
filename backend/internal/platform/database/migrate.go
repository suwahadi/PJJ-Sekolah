package database

import (
	"context"
	"fmt"
	"io/fs"
	"log/slog"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
	"github.com/riverqueue/river/rivermigrate"

	"pjj/db"
	"pjj/internal/platform/config"
)

func newGooseProvider(d *DB) (*goose.Provider, error) {
	sqlDB := stdlib.OpenDBFromPool(d.pool)
	return goose.NewProvider(goose.DialectPostgres, sqlDB, db.Migrations())
}

func (d *DB) MigrateUp(ctx context.Context, logger *slog.Logger) error {
	if _, err := d.pool.Exec(ctx, "CREATE SCHEMA IF NOT EXISTS "+pgx.Identifier{config.JobSchema}.Sanitize()); err != nil {
		return fmt.Errorf("job schema: %w", err)
	}
	migrator, err := rivermigrate.New(riverpgxv5.New(d.pool), &rivermigrate.Config{Schema: config.JobSchema})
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

func LatestMigration() (int64, error) {
	names, err := fs.Glob(db.Migrations(), "*.sql")
	if err != nil {
		return 0, err
	}
	var latest int64
	for _, name := range names {
		prefix, _, _ := strings.Cut(name, "_")
		version, err := strconv.ParseInt(prefix, 10, 64)
		if err != nil {
			return 0, fmt.Errorf("migration %s: %w", name, err)
		}
		latest = max(latest, version)
	}
	return latest, nil
}
