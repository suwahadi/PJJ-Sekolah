package upload_test

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/google/uuid"

	"pjj/internal/app/apptest"
	"pjj/internal/modules/setting"
	"pjj/internal/modules/upload"
	"pjj/internal/platform/storage"
)

func TestSwitchingBackendMigratesObjects(t *testing.T) {
	env := apptest.New(t)
	ctx := context.Background()
	teacher := env.School(t).Teacher(t)

	first, err := env.Uploads.Upload(ctx, teacher, upload.PurposeMaterial, "satu.docx", bytes.NewReader(docxBytes(t, false)))
	if err != nil {
		t.Fatal(err)
	}
	second, err := env.Uploads.Upload(ctx, teacher, upload.PurposeMaterial, "dua.docx", bytes.NewReader(docxBytes(t, false)))
	if err != nil {
		t.Fatal(err)
	}
	if first.Backend != storage.BackendLocal {
		t.Fatalf("uploads record the active backend, got %q", first.Backend)
	}
	delete(env.Files.Objects, second.ObjectKey)

	env.Files.Switch(storage.BackendExternal)
	status, err := env.Uploads.MigrationStatus(ctx)
	if err != nil || status.Backend != storage.BackendExternal || status.Pending != 2 {
		t.Fatalf("both files wait for migration: %v %+v", err, status)
	}
	moved, more, err := env.Uploads.MigrateObjects(ctx)
	if err != nil || more || moved != 1 {
		t.Fatalf("one file migrates and the missing one is skipped: %v %d %v", err, moved, more)
	}
	if env.Files.Has(first.ObjectKey) || !env.Files.HasRemote(first.ObjectKey) {
		t.Fatal("a migrated object lives only in the new backend")
	}
	migrated, err := env.Uploads.Get(ctx, first.ID)
	if err != nil || migrated.Backend != storage.BackendExternal {
		t.Fatalf("the file row follows its object: %v %+v", err, migrated)
	}
	url, err := env.Uploads.DownloadURL(ctx, teacher, first.ID, false)
	if err != nil || !strings.Contains(url, "/external/") {
		t.Fatalf("downloads are signed by the file's backend: %v %s", err, url)
	}
	if moved, _, err := env.Uploads.MigrateObjects(ctx); err != nil || moved != 0 {
		t.Fatalf("migration is idempotent: %v %d", err, moved)
	}

	fresh, err := env.Uploads.Upload(ctx, teacher, upload.PurposeMaterial, "tiga.docx", bytes.NewReader(docxBytes(t, false)))
	if err != nil || fresh.Backend != storage.BackendExternal || !env.Files.HasRemote(fresh.ObjectKey) {
		t.Fatalf("new uploads go to the active backend: %v %+v", err, fresh)
	}
}

func TestStorageSettingsScheduleMigration(t *testing.T) {
	env := apptest.New(t)
	env.Queue.Take()
	env.SetSetting(t, setting.GroupStorage, setting.KeyStorageRegion, "id-jkt")
	for _, job := range env.Queue.Take() {
		if _, ok := job.(upload.MigrateObjectsArgs); ok {
			return
		}
	}
	t.Fatal("changing storage settings must queue an object migration")
}

func TestReconcileRemovesUnknownObjects(t *testing.T) {
	env := apptest.New(t)
	ctx := context.Background()
	teacher := env.School(t).Teacher(t)
	known, err := env.Uploads.Upload(ctx, teacher, upload.PurposeMaterial, "ada.docx", bytes.NewReader(docxBytes(t, false)))
	if err != nil {
		t.Fatal(err)
	}
	stray := upload.PurposeMaterial + "/" + uuid.Must(uuid.NewV7()).String()
	foreign := "lain/arsip.zip"
	env.Files.Objects[stray] = []byte("yatim")
	env.Files.Objects[foreign] = []byte("bukan milik aplikasi")

	removed, err := env.Uploads.ReconcileBucket(ctx)
	if err != nil || removed != 1 {
		t.Fatalf("only the orphaned object is removed: %v %d", err, removed)
	}
	if env.Files.Has(stray) || !env.Files.Has(known.ObjectKey) || !env.Files.Has(foreign) {
		t.Fatal("reconcile keeps known objects and keys the application does not own")
	}
}
