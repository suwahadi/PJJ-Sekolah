package database

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"pjj/internal/platform/config"
	"pjj/internal/platform/database/query"
	"pjj/internal/platform/fault"
)

type DB struct {
	pool *pgxpool.Pool
}

func Open(ctx context.Context, url string, statementTimeout time.Duration) (*DB, error) {
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, fmt.Errorf("parse database url: %w", err)
	}
	cfg.MaxConns = config.DatabaseMaxConns
	cfg.MinConns = config.DatabaseMinConns
	cfg.MaxConnLifetime = config.DatabaseConnLifetime
	cfg.MaxConnLifetimeJitter = config.DatabaseConnJitter
	cfg.MaxConnIdleTime = config.DatabaseConnIdleTime
	cfg.HealthCheckPeriod = config.DatabaseHealthCheck
	cfg.ConnConfig.RuntimeParams["timezone"] = "UTC"
	if statementTimeout > 0 {
		cfg.ConnConfig.RuntimeParams["statement_timeout"] = strconv.FormatInt(statementTimeout.Milliseconds(), 10)
	}
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}
	return &DB{pool: pool}, nil
}

func (d *DB) Pool() *pgxpool.Pool {
	return d.pool
}

func (d *DB) Close() {
	d.pool.Close()
}

func (d *DB) Ping(ctx context.Context) error {
	return d.pool.Ping(ctx)
}

type txKey struct{}

func TxFrom(ctx context.Context) (pgx.Tx, bool) {
	tx, ok := ctx.Value(txKey{}).(pgx.Tx)
	return tx, ok
}

func (d *DB) Conn(ctx context.Context) query.DBTX {
	if tx, ok := TxFrom(ctx); ok {
		return tx
	}
	return d.pool
}

func (d *DB) Q(ctx context.Context) *query.Queries {
	return query.New(d.Conn(ctx))
}

func (d *DB) InTx(ctx context.Context, fn func(ctx context.Context) error) error {
	if _, ok := TxFrom(ctx); ok {
		return fn(ctx)
	}
	tx, err := d.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	defer func() { _ = tx.Rollback(context.WithoutCancel(ctx)) }()
	if err := fn(context.WithValue(ctx, txKey{}, tx)); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return MapError(err)
	}
	return nil
}

func IsNotFound(err error) bool {
	return errors.Is(err, pgx.ErrNoRows)
}

const (
	uniqueViolation     = "23505"
	foreignKeyViolation = "23503"
	checkViolation      = "23514"
	exclusionViolation  = "23P01"
)

func UniqueConstraint(err error) (string, bool) {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == uniqueViolation {
		return pgErr.ConstraintName, true
	}
	return "", false
}

func MapError(err error) error {
	if err == nil {
		return nil
	}
	if IsNotFound(err) {
		return fault.ErrNotFound
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case uniqueViolation, exclusionViolation:
			return fault.Wrap(fault.Conflict, fault.ErrConflict.Code, err)
		case foreignKeyViolation:
			return fault.Wrap(fault.Conflict, "common.in_use", err)
		case checkViolation:
			return fault.Wrap(fault.Invalid, fault.CodeInvalidValue, err)
		}
	}
	return err
}

func (d *DB) Reset() {
	d.pool.Reset()
}
