package app_test

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/google/uuid"

	"pjj/internal/app/apptest"
	"pjj/internal/modules/backup"
)

func TestBackupEndpointsOverHTTP(t *testing.T) {
	env := apptest.New(t)
	env.RequirePGTools(t)
	server := env.Server(t)
	admin := newClient(t, server.URL)
	admin.signIn("admin", env.AdminPassword, "operator-sekolah-2026")

	status, body := admin.json(http.MethodPost, "/admin/backups", nil)
	if status != http.StatusAccepted {
		t.Fatalf("backup request failed: %d %v", status, body)
	}
	id := uuid.MustParse(body["data"].(map[string]any)["id"].(string))
	for _, job := range env.Queue.Take() {
		if args, ok := job.(backup.RunArgs); ok {
			if err := env.Backups.Run(context.Background(), args.BackupID); err != nil {
				t.Fatal(err)
			}
		}
	}
	status, body = admin.json(http.MethodGet, "/admin/backups", nil)
	items := body["data"].([]any)
	if status != http.StatusOK || len(items) != 1 || items[0].(map[string]any)["status"] != backup.StatusSucceeded {
		t.Fatalf("unexpected list %d %v", status, body)
	}
	download := admin.do(http.MethodGet, "/admin/backups/"+id.String()+"/download", "", nil)
	if download.status != http.StatusOK || download.header.Get("Content-Type") != "application/octet-stream" {
		t.Fatalf("download failed: %d %s", download.status, download.header)
	}
	saved := filepath.Join(t.TempDir(), "unduhan.pjjbak")
	if err := os.WriteFile(saved, download.body, 0o600); err != nil {
		t.Fatal(err)
	}
	if manifest, err := env.Backups.Inspect(saved, ""); err != nil || manifest.Format != 1 {
		t.Fatalf("the download must be a self-contained archive: %v %+v", err, manifest)
	}

	status, body = admin.json(http.MethodPost, "/admin/backups/"+id.String()+"/restore", map[string]string{"password": "bukan-password"})
	if status != http.StatusUnprocessableEntity {
		t.Fatalf("restore needs the current password: %d %v", status, body)
	}
	status, body = admin.json(http.MethodGet, "/admin/system/status", nil)
	data := body["data"].(map[string]any)
	if status != http.StatusOK || data["last_successful_backup"] == nil || data["certificate_expires_at"] == nil || data["last_download_at"] == nil ||
		data["storage"].(map[string]any)["backend"] != "local" {
		t.Fatalf("unexpected status %d %v", status, body)
	}
}
