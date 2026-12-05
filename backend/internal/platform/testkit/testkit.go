package testkit

import (
	"context"
	"crypto/rand"
	"fmt"
	"hash/fnv"
	"io"
	"log/slog"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/redis/go-redis/v9"

	"pjj/internal/platform/cache"
	"pjj/internal/platform/clock"
	"pjj/internal/platform/config"
	"pjj/internal/platform/crypto"
	"pjj/internal/platform/database"
)

const (
	databaseEnv = "TEST_DATABASE_URL"
	redisEnv    = "TEST_REDIS_URL"
	redisDBs    = 16
)

func Logger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func Clock() *clock.Manual {
	return clock.NewManual(time.Date(2026, 12, 7, 2, 0, 0, 0, time.UTC))
}

func Keyring(t testing.TB) *crypto.Keyring {
	t.Helper()
	master := make([]byte, 32)
	_, _ = rand.Read(master)
	keyring, err := crypto.NewKeyring(master)
	if err != nil {
		t.Fatal(err)
	}
	return keyring
}

func DB(t testing.TB) *database.DB {
	t.Helper()
	adminURL := os.Getenv(databaseEnv)
	if adminURL == "" {
		t.Skipf("%s is not set; skipping integration test", databaseEnv)
	}
	ctx := context.Background()
	admin, err := pgx.Connect(ctx, adminURL)
	if err != nil {
		t.Fatalf("connect admin database: %v", err)
	}
	name := fmt.Sprintf("pjj_test_%d", time.Now().UnixNano())
	if _, err := admin.Exec(ctx, "CREATE DATABASE "+pgx.Identifier{name}.Sanitize()); err != nil {
		t.Fatalf("create test database: %v", err)
	}
	parsed, err := url.Parse(adminURL)
	if err != nil {
		t.Fatal(err)
	}
	parsed.Path = "/" + name
	db, err := database.Open(ctx, parsed.String(), config.NoStatementTimeout)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.MigrateUp(ctx, Logger()); err != nil {
		t.Fatalf("migrate test database: %v", err)
	}
	t.Cleanup(func() {
		db.Close()
		_, _ = admin.Exec(context.Background(), "DROP DATABASE IF EXISTS "+pgx.Identifier{name}.Sanitize()+" WITH (FORCE)")
		_ = admin.Close(context.Background())
	})
	return db
}

func Cache(t testing.TB) *cache.Cache {
	t.Helper()
	raw := os.Getenv(redisEnv)
	if raw == "" {
		t.Skipf("%s is not set; skipping integration test", redisEnv)
	}
	opts, err := redis.ParseURL(raw)
	if err != nil {
		t.Fatal(err)
	}
	hasher := fnv.New32a()
	_, _ = hasher.Write([]byte(strings.Split(t.Name(), "/")[0]))
	opts.DB = int(hasher.Sum32() % redisDBs)
	client := redis.NewClient(opts)
	if err := client.FlushDB(context.Background()).Err(); err != nil {
		t.Fatalf("flush redis: %v", err)
	}
	t.Cleanup(func() { _ = client.Close() })
	return cache.New(client)
}
