package backup_test

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"pjj/internal/app/apptest"
	"pjj/internal/modules/audit"
	"pjj/internal/modules/backup"
	"pjj/internal/modules/notification"
	"pjj/internal/modules/setting"
	"pjj/internal/modules/upload"
	"pjj/internal/platform/access"
	"pjj/internal/platform/config"
	"pjj/internal/platform/database"
	"pjj/internal/platform/fault"
)

func auditActions(t *testing.T, env *apptest.Env) map[string]bool {
	t.Helper()
	entity := "backup"
	logs, err := env.Audit.List(context.Background(), audit.Filter{Entity: &entity}, database.Page{Limit: 50})
	if err != nil {
		t.Fatal(err)
	}
	actions := map[string]bool{}
	for _, entry := range logs {
		if entry.Action == "backup.create" && (entry.ActorName == nil || *entry.ActorName != "Administrator") {
			t.Fatalf("manual backup audit must carry the actor name, got %v", entry.ActorName)
		}
		actions[entry.Action] = true
	}
	return actions
}

func runQueued(t *testing.T, env *apptest.Env) {
	t.Helper()
	for _, job := range env.Queue.Take() {
		if args, ok := job.(backup.RunArgs); ok {
			if err := env.Backups.Run(context.Background(), args.BackupID); err != nil {
				t.Fatal(err)
			}
		}
	}
}

func exportFull(t *testing.T, env *apptest.Env, id uuid.UUID) string {
	t.Helper()
	ctx := context.Background()
	export, err := env.Backups.Open(ctx, env.Admin, id)
	if err != nil {
		t.Fatal(err)
	}
	defer export.Close()
	if !export.Incremental {
		t.Fatal("new backups keep their objects in the object store")
	}
	path := filepath.Join(t.TempDir(), "full.pjjbak")
	out, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = out.Close() }()
	if err := env.Backups.WriteFull(ctx, export, out); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestBackupAndRestore(t *testing.T) {
	env := apptest.New(t)
	env.RequirePGTools(t)
	ctx := context.Background()
	school := env.School(t)
	teacher := school.Teacher(t)
	kept, err := env.Uploads.Upload(ctx, teacher, upload.PurposeMaterial, "modul.pdf", bytes.NewReader([]byte("%PDF-1.4\nisi materi\n%%EOF\n")))
	if err != nil {
		t.Fatal(err)
	}

	if err := env.Backups.Schedule(ctx); err != nil {
		t.Fatal(err)
	}
	if err := env.Backups.Schedule(ctx); err != nil {
		t.Fatal(err)
	}
	queued := env.Queue.Take()
	if len(queued) != 1 {
		t.Fatalf("the daily slot must be queued once, got %d jobs", len(queued))
	}
	scheduled := queued[0].(backup.RunArgs)
	if _, err := env.Backups.Create(ctx, env.Admin); !fault.HasCode(err, "backup.busy") {
		t.Fatalf("only one backup may run at a time, got %v", err)
	}
	if err := env.Backups.Run(ctx, scheduled.BackupID); err != nil {
		t.Fatal(err)
	}
	b, err := env.Backups.Get(ctx, scheduled.BackupID)
	if err != nil {
		t.Fatal(err)
	}
	if b.Status != backup.StatusSucceeded || b.Kind != backup.KindScheduled || b.FileName == nil || *b.SizeBytes == 0 || *b.ObjectCount != 1 {
		t.Fatalf("unexpected backup %+v", b)
	}
	path := filepath.Join(env.Config.BackupDir, *b.FileName)
	manifest, err := env.Backups.Inspect(path, *b.Checksum)
	if err != nil {
		t.Fatal(err)
	}
	latest, _ := database.LatestMigration()
	if manifest.SchemaVersion != latest || !manifest.IncludeFiles || manifest.Format != 2 || manifest.Objects != 1 || len(manifest.Entries) != 2 {
		t.Fatalf("unexpected manifest %+v", manifest)
	}
	if _, err := env.Backups.Inspect(path, "00"); !fault.HasCode(err, "backup.checksum_mismatch") {
		t.Fatalf("checksum must be verified, got %v", err)
	}
	raw, _ := os.ReadFile(path)
	raw[len(raw)/2] ^= 0xff
	broken := filepath.Join(t.TempDir(), "broken.pjjbak")
	if err := os.WriteFile(broken, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := env.Backups.Inspect(broken, ""); !fault.HasCode(err, "backup.corrupt") {
		t.Fatalf("tampered files must be rejected, got %v", err)
	}

	full := exportFull(t, env, b.ID)
	fullManifest, err := env.Backups.Inspect(full, "")
	if err != nil {
		t.Fatal(err)
	}
	if fullManifest.Format != 1 || fullManifest.Objects != 1 || len(fullManifest.Entries) != 2 ||
		fullManifest.Entries[0].Name != "objects/"+kept.ObjectKey {
		t.Fatalf("the download must be a self-contained archive, got %+v", fullManifest)
	}

	later := school.Teacher(t)
	delete(env.Files.Objects, kept.ObjectKey)
	stray := "material/" + uuid.Must(uuid.NewV7()).String()
	env.Files.Objects[stray] = []byte("sisa")
	env.SetSetting(t, setting.GroupSchool, setting.KeySchoolName, "Nama Setelah Backup")

	if _, err := env.Backups.RequestRestore(ctx, env.Admin, b.ID, "salah"); !fault.HasCode(err, fault.CodeValidation) {
		t.Fatalf("restore needs the admin password, got %v", err)
	}
	requested, err := env.Backups.RequestRestore(ctx, env.Admin, b.ID, env.AdminPassword)
	if err != nil || requested.RestoreStatus == nil || *requested.RestoreStatus != backup.StatusPending {
		t.Fatalf("restore request failed: %v %+v", err, requested)
	}
	if !env.Settings.Bool(ctx, setting.KeyMaintenanceMode) {
		t.Fatal("a pending restore puts the system in maintenance mode")
	}
	var restoreArgs backup.RestoreArgs
	for _, job := range env.Queue.Take() {
		if args, ok := job.(backup.RestoreArgs); ok {
			restoreArgs = args
		}
	}
	if restoreArgs.BackupID != b.ID || restoreArgs.Maintenance {
		t.Fatalf("restore job not queued: %+v", restoreArgs)
	}
	if err := env.Backups.RunRestore(ctx, backup.RestoreRequest(restoreArgs)); err != nil {
		t.Fatal(err)
	}

	if _, err := env.Users.Get(ctx, access.RoleTeacher, later.UserID); !fault.HasCode(err, fault.ErrNotFound.Code) {
		t.Fatalf("data created after the backup must be gone, got %v", err)
	}
	if !env.Files.Has(kept.ObjectKey) {
		t.Fatal("files must be restored")
	}
	if env.Files.Has(stray) {
		t.Fatal("objects unknown to the restored database must be removed")
	}
	if env.Settings.String(ctx, setting.KeySchoolName) == "Nama Setelah Backup" || env.Settings.Bool(ctx, setting.KeyMaintenanceMode) {
		t.Fatal("settings must come from the backup")
	}
	restored, err := env.Backups.Get(ctx, b.ID)
	if err != nil || restored.RestoreStatus == nil || *restored.RestoreStatus != backup.StatusSucceeded || restored.DownloadedAt == nil {
		t.Fatalf("backup history must survive the restore: %v %+v", err, restored)
	}
	actions := auditActions(t, env)
	if !actions["backup.restored"] {
		t.Fatalf("the restore must be audited: %v", actions)
	}

	delete(env.Files.Objects, kept.ObjectKey)
	env.Files.Objects[stray] = []byte("sisa")
	if err := env.Backups.RestoreFile(ctx, full, ""); err != nil {
		t.Fatalf("self-contained archives must restore: %v", err)
	}
	if !env.Files.Has(kept.ObjectKey) || env.Files.Has(stray) {
		t.Fatal("a self-contained archive restores its own objects")
	}
	env.Queue.Take()

	stored := filepath.Join(env.Config.BackupDir, "objects", kept.ObjectKey+".obj")
	env.SetSetting(t, setting.GroupBackup, setting.KeyBackupRetentionCount, 1)
	for range 2 {
		env.Clock.Advance(time.Minute)
		if _, err := env.Backups.Create(ctx, env.Admin); err != nil {
			t.Fatal(err)
		}
		runQueued(t, env)
	}
	list, err := env.Backups.List(ctx, database.Page{Limit: 10})
	if err != nil || len(list) != 1 {
		t.Fatalf("retention keeps one backup, got %v %d", err, len(list))
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("expired files must be removed, got %v", err)
	}
	if !auditActions(t, env)["backup.create"] {
		t.Fatal("manual backups must be audited")
	}
	if _, err := os.Stat(stored); err != nil {
		t.Fatalf("objects referenced by a kept backup stay in the store: %v", err)
	}
	env.SetSetting(t, setting.GroupBackup, setting.KeyBackupIncludeFiles, false)
	env.Clock.Advance(time.Minute)
	if _, err := env.Backups.Create(ctx, env.Admin); err != nil {
		t.Fatal(err)
	}
	runQueued(t, env)
	if _, err := os.Stat(stored); !os.IsNotExist(err) {
		t.Fatalf("unreferenced objects must be swept, got %v", err)
	}

	status, err := env.Backups.Status(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if status.SchemaVersion != latest || status.LatestMigration != latest || status.Disk == nil || status.LastSuccess == nil ||
		status.CertificateExpiry == nil || !status.BackupDirectory || status.CertificateExpiring {
		t.Fatalf("unexpected status %+v", status)
	}
	env.Clock.Set(status.CertificateExpiry.Add(-config.CertificateWarning + time.Hour))
	status, err = env.Backups.Status(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !status.CertificateExpiring {
		t.Fatal("a certificate inside the warning window must be flagged")
	}
}

func TestBackupFailureAndReminder(t *testing.T) {
	env := apptest.New(t)
	ctx := context.Background()
	failing, err := env.Backups.Create(ctx, env.Admin)
	if err != nil {
		t.Fatal(err)
	}
	env.Queue.Take()
	if err := os.RemoveAll(env.Config.BackupDir); err != nil {
		t.Fatal(err)
	}
	if err := env.Backups.Run(ctx, failing.ID); err != nil {
		t.Fatal(err)
	}
	failed, _ := env.Backups.Get(ctx, failing.ID)
	if failed.Status != backup.StatusFailed || failed.ErrorCode == nil || *failed.ErrorCode != "backup.directory_missing" {
		t.Fatalf("unexpected failed backup %+v", failed)
	}
	if created, err := env.Notifications.Fanout(ctx, notification.TopicBackupFailed, failing.ID); err != nil || created != 1 {
		t.Fatalf("admins must hear about failed backups: %v %d", err, created)
	}
	if _, err := env.Backups.Create(ctx, env.Admin); !fault.HasCode(err, "backup.directory_missing") {
		t.Fatalf("backups need the directory, got %v", err)
	}
	if _, err := env.Backups.RequestRestore(ctx, env.Admin, failing.ID, env.AdminPassword); !fault.HasCode(err, "backup.not_ready") {
		t.Fatalf("failed backups cannot be restored, got %v", err)
	}
	if _, err := env.Backups.Open(ctx, env.Admin, failing.ID); !fault.HasCode(err, "backup.not_ready") {
		t.Fatalf("failed backups cannot be downloaded, got %v", err)
	}
}

func TestDownloadReminder(t *testing.T) {
	env := apptest.New(t)
	env.RequirePGTools(t)
	ctx := context.Background()
	env.SetSetting(t, setting.GroupBackup, setting.KeyBackupIncludeFiles, false)
	env.Clock.Advance(time.Minute)
	if _, err := env.Backups.Create(ctx, env.Admin); err != nil {
		t.Fatal(err)
	}
	runQueued(t, env)
	if err := env.Backups.Remind(ctx); err != nil || len(env.Queue.Take()) != 0 {
		t.Fatalf("a fresh backup needs no reminder: %v", err)
	}
	env.Clock.Advance(8 * 24 * time.Hour)
	if err := env.Backups.Remind(ctx); err != nil {
		t.Fatal(err)
	}
	var event notification.FanoutArgs
	for _, job := range env.Queue.Take() {
		if args, ok := job.(notification.FanoutArgs); ok {
			event = args
		}
	}
	if event.Topic != notification.TopicBackupReminder {
		t.Fatalf("an old undownloaded backup triggers a reminder, got %+v", event)
	}
	if created, err := env.Notifications.Fanout(ctx, event.Topic, event.EntityID); err != nil || created != 1 {
		t.Fatalf("reminder not delivered: %v %d", err, created)
	}
	if created, _ := env.Notifications.Fanout(ctx, event.Topic, event.EntityID); created != 0 {
		t.Fatal("the same reminder period must not be repeated")
	}
	items, err := env.Notifications.List(ctx, env.Admin, false, database.Page{Limit: 5})
	if err != nil || len(items) != 1 || items[0].Title() != "Backup belum diunduh" {
		t.Fatalf("unexpected notifications %v %+v", err, items)
	}
}

func TestBrokenDumpLeavesDatabaseUntouched(t *testing.T) {
	env := apptest.New(t)
	env.RequirePGTools(t)
	ctx := context.Background()
	if err := env.Tools.Restore(ctx, strings.NewReader("PGDMP-broken")); err == nil {
		t.Fatal("a broken dump must fail")
	}
	if _, err := env.Users.Get(ctx, access.RoleAdmin, env.Admin.UserID); err != nil {
		t.Fatalf("a failed restore must roll back completely: %v", err)
	}
}
