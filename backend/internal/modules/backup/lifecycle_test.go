package backup_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/google/uuid"

	"pjj/internal/app/apptest"
	"pjj/internal/modules/backup"
	"pjj/internal/modules/setting"
	"pjj/internal/platform/config"
)

func queuedBackupID(t *testing.T, env *apptest.Env) uuid.UUID {
	t.Helper()
	b, err := env.Backups.Create(context.Background(), env.Admin)
	if err != nil {
		t.Fatal(err)
	}
	env.Queue.Take()
	return b.ID
}

func insertBackup(t *testing.T, env *apptest.Env, status, fileName string, size int64, createdAt time.Time) uuid.UUID {
	t.Helper()
	var id uuid.UUID
	err := env.DB.Pool().QueryRow(context.Background(),
		"INSERT INTO backups (kind, status, include_files, file_name, size_bytes, created_at) VALUES ('manual', $1, true, NULLIF($2, ''), $3, $4) RETURNING id",
		status, fileName, size, createdAt).Scan(&id)
	if err != nil {
		t.Fatal(err)
	}
	if fileName != "" {
		if err := os.WriteFile(filepath.Join(env.Config.BackupDir, fileName), []byte("arsip"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return id
}

func backupExists(t *testing.T, env *apptest.Env, id uuid.UUID) bool {
	t.Helper()
	var exists bool
	if err := env.DB.Pool().QueryRow(context.Background(), "SELECT EXISTS (SELECT 1 FROM backups WHERE id = $1)", id).Scan(&exists); err != nil {
		t.Fatal(err)
	}
	return exists
}

func partial(env *apptest.Env, name string) string {
	return filepath.Join(env.Config.BackupDir, "."+name+".partial")
}

func TestRecoverFailsStaleRunsAndRemovesAbandonedPartials(t *testing.T) {
	env := apptest.New(t)
	ctx := context.Background()
	id := queuedBackupID(t, env)
	if _, err := env.DB.Pool().Exec(ctx, "UPDATE backups SET status = 'running', started_at = $2 WHERE id = $1", id, env.Clock.Now()); err != nil {
		t.Fatal(err)
	}
	active, abandoned := partial(env, id.String()), partial(env, uuid.NewString())
	for _, path := range []string{active, abandoned} {
		if err := os.WriteFile(path, []byte("sebagian"), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	failed, err := env.Backups.Recover(ctx)
	if err != nil || failed != 0 {
		t.Fatalf("a fresh run must be left alone, got %d %v", failed, err)
	}
	if _, err := os.Stat(active); err != nil {
		t.Fatalf("the partial of a running backup must stay, got %v", err)
	}
	if _, err := os.Stat(abandoned); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("an abandoned partial must be removed, got %v", err)
	}

	env.Clock.Advance(config.BackupJobTimeout + time.Minute)
	failed, err = env.Backups.Recover(ctx)
	if err != nil || failed != 1 {
		t.Fatalf("expected the stale run failed, got %d %v", failed, err)
	}
	if _, err := os.Stat(active); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("the partial of a failed run must be removed, got %v", err)
	}
	b, err := env.Backups.Get(ctx, id)
	if err != nil || b.Status != backup.StatusFailed || b.ErrorCode == nil || *b.ErrorCode != "backup.interrupted" {
		t.Fatalf("expected an interrupted backup, got %+v %v", b, err)
	}
	if err := env.Backups.Run(ctx, id); err != nil {
		t.Fatal(err)
	}
	if b, _ := env.Backups.Get(ctx, id); b.Status != backup.StatusFailed {
		t.Fatalf("a rescued job must not restart a failed backup, got %s", b.Status)
	}
}

func TestBackupFailsWhenDiskIsFull(t *testing.T) {
	env := apptest.New(t)
	ctx := context.Background()
	now := env.Clock.Now()
	kept := insertBackup(t, env, backup.StatusSucceeded, "pjj-backup-lama.pjjbak", 1000, now.Add(-time.Hour))
	oldFailure := insertBackup(t, env, backup.StatusFailed, "", 0, now.Add(-config.FailedBackupRetention-time.Hour))
	recentFailure := insertBackup(t, env, backup.StatusFailed, "", 0, now.Add(-time.Hour))
	env.Backups.SetFreeSpace(func(string) (uint64, error) { return 1100, nil })
	id := queuedBackupID(t, env)

	if err := env.Backups.Run(ctx, id); err != nil {
		t.Fatal(err)
	}
	b, err := env.Backups.Get(ctx, id)
	if err != nil || b.Status != backup.StatusFailed || b.ErrorCode == nil || *b.ErrorCode != "backup.disk_full" {
		t.Fatalf("expected a disk full failure, got %+v %v", b, err)
	}
	if !backupExists(t, env, kept) {
		t.Fatal("the only good backup must never be pruned to make room")
	}
	if backupExists(t, env, oldFailure) || !backupExists(t, env, recentFailure) {
		t.Fatal("failed backups must be removed only after the retention window")
	}
}

func TestBackupPrunesOldestToMakeRoom(t *testing.T) {
	env := apptest.New(t)
	env.RequirePGTools(t)
	ctx := context.Background()
	env.SetSetting(t, setting.GroupBackup, setting.KeyBackupRetentionCount, 2)
	now := env.Clock.Now()
	oldest := insertBackup(t, env, backup.StatusSucceeded, "pjj-backup-1.pjjbak", 10, now.Add(-2*time.Hour))
	newer := insertBackup(t, env, backup.StatusSucceeded, "pjj-backup-2.pjjbak", 10, now.Add(-time.Hour))
	oldestFile := filepath.Join(env.Config.BackupDir, "pjj-backup-1.pjjbak")
	env.Backups.SetFreeSpace(func(string) (uint64, error) {
		if _, err := os.Stat(oldestFile); err == nil {
			return 1, nil
		}
		return 1 << 40, nil
	})
	id := queuedBackupID(t, env)

	if err := env.Backups.Run(ctx, id); err != nil {
		t.Fatal(err)
	}
	if b, _ := env.Backups.Get(ctx, id); b.Status != backup.StatusSucceeded {
		t.Fatalf("the backup must succeed once space is freed, got %+v", b)
	}
	if backupExists(t, env, oldest) || !backupExists(t, env, newer) {
		t.Fatal("only the oldest backup may be pruned to make room")
	}
}
