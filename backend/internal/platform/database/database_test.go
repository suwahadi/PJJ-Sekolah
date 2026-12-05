package database_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"

	"pjj/internal/platform/config"
	"pjj/internal/platform/database"
	"pjj/internal/platform/testkit"
)

func TestStatementTimeoutCancelsSlowQueries(t *testing.T) {
	url := testkit.DB(t).Pool().Config().ConnString()
	ctx := context.Background()
	db, err := database.Open(ctx, url, 200*time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	_, err = db.Pool().Exec(ctx, "SELECT pg_sleep(2)")
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != "57014" {
		t.Fatalf("a slow statement must be cancelled by the server, got %v", err)
	}

	unbounded, err := database.Open(ctx, url, config.NoStatementTimeout)
	if err != nil {
		t.Fatal(err)
	}
	defer unbounded.Close()
	var setting string
	if err := unbounded.Pool().QueryRow(ctx, "SHOW statement_timeout").Scan(&setting); err != nil || setting != "0" {
		t.Fatalf("migrations and CLI tasks must run without a statement timeout, got %q %v", setting, err)
	}
}
