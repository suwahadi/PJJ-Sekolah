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
	name := items[0].(map[string]any)["file_name"].(string)
	onDisk, err := os.ReadFile(filepath.Join(env.Config.BackupDir, name))
	if err != nil {
		t.Fatal(err)
	}
	download := admin.do(http.MethodGet, "/admin/backups/"+id.String()+"/download", "", nil)
	if download.status != http.StatusOK || string(download.body) != string(onDisk) || download.header.Get("Content-Type") != "application/octet-stream" {
		t.Fatalf("download failed: %d %s", download.status, download.header)
	}

	status, body = admin.json(http.MethodPost, "/admin/backups/"+id.String()+"/restore", map[string]string{"password": "bukan-password"})
	if status != http.StatusUnprocessableEntity {
		t.Fatalf("restore needs the current password: %d %v", status, body)
	}
	status, body = admin.json(http.MethodGet, "/admin/system/status", nil)
	data := body["data"].(map[string]any)
	if status != http.StatusOK || data["last_successful_backup"] == nil || data["certificate_expires_at"] == nil || data["last_download_at"] == nil {
		t.Fatalf("unexpected status %d %v", status, body)
	}
}
