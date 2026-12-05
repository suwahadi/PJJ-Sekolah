package backup

import (
	"time"

	"github.com/google/uuid"

	"pjj/internal/platform/i18n"
)

type restoreRequest struct {
	Password string `json:"password"`
}

type backupResponse struct {
	ID                 uuid.UUID  `json:"id"`
	Kind               string     `json:"kind"`
	Status             string     `json:"status"`
	IncludeFiles       bool       `json:"include_files"`
	FileName           *string    `json:"file_name"`
	SizeBytes          *int64     `json:"size_bytes"`
	Checksum           *string    `json:"checksum"`
	ObjectCount        *int32     `json:"object_count"`
	SchemaVersion      *int64     `json:"schema_version"`
	AppVersion         *string    `json:"app_version"`
	Error              *string    `json:"error"`
	ScheduledFor       *time.Time `json:"scheduled_for"`
	CreatedAt          time.Time  `json:"created_at"`
	StartedAt          *time.Time `json:"started_at"`
	FinishedAt         *time.Time `json:"finished_at"`
	DownloadedAt       *time.Time `json:"downloaded_at"`
	RestoreStatus      *string    `json:"restore_status"`
	RestoreRequestedAt *time.Time `json:"restore_requested_at"`
	RestoreFinishedAt  *time.Time `json:"restore_finished_at"`
	RestoreError       *string    `json:"restore_error"`
}

func message(code *string) *string {
	if code == nil {
		return nil
	}
	text := i18n.T(*code, nil)
	return &text
}

func toBackup(b Backup) backupResponse {
	return backupResponse{
		ID: b.ID, Kind: b.Kind, Status: b.Status, IncludeFiles: b.IncludeFiles, FileName: b.FileName, SizeBytes: b.SizeBytes,
		Checksum: b.Checksum, ObjectCount: b.ObjectCount, SchemaVersion: b.SchemaVersion, AppVersion: b.AppVersion,
		Error: message(b.ErrorCode), ScheduledFor: b.ScheduledFor, CreatedAt: b.CreatedAt, StartedAt: b.StartedAt,
		FinishedAt: b.FinishedAt, DownloadedAt: b.DownloadedAt, RestoreStatus: b.RestoreStatus,
		RestoreRequestedAt: b.RestoreRequestedAt, RestoreFinishedAt: b.RestoreFinishedAt, RestoreError: message(b.RestoreError),
	}
}

func toOptional(b *Backup) *backupResponse {
	if b == nil {
		return nil
	}
	out := toBackup(*b)
	return &out
}

type diskResponse struct {
	TotalBytes uint64 `json:"total_bytes"`
	FreeBytes  uint64 `json:"free_bytes"`
}

type statusResponse struct {
	Version              string          `json:"version"`
	SchemaVersion        int64           `json:"schema_version"`
	LatestMigration      int64           `json:"latest_migration"`
	DatabaseBytes        int64           `json:"database_bytes"`
	Disk                 *diskResponse   `json:"disk"`
	BackupDirectory      bool            `json:"backup_directory_ready"`
	BackupEnabled        bool            `json:"backup_enabled"`
	LastBackup           *backupResponse `json:"last_backup"`
	LastSuccessfulBackup *backupResponse `json:"last_successful_backup"`
	LastDownloadAt       *time.Time      `json:"last_download_at"`
	CertificateExpiresAt *time.Time      `json:"certificate_expires_at"`
	CertificateExpiring  bool            `json:"certificate_expiring"`
	MaintenanceMode      bool            `json:"maintenance_mode"`
	Storage              *storageStatus  `json:"storage"`
}

type storageStatus struct {
	Backend        string `json:"backend"`
	PendingObjects int64  `json:"pending_objects"`
}

func toStatus(s Status) statusResponse {
	out := statusResponse{
		Version: s.Version, SchemaVersion: s.SchemaVersion, LatestMigration: s.LatestMigration, DatabaseBytes: s.DatabaseBytes,
		BackupDirectory: s.BackupDirectory, BackupEnabled: s.BackupEnabled, LastBackup: toOptional(s.LastBackup),
		LastSuccessfulBackup: toOptional(s.LastSuccess), LastDownloadAt: s.LastDownloadAt,
		CertificateExpiresAt: s.CertificateExpiry, CertificateExpiring: s.CertificateExpiring, MaintenanceMode: s.Maintenance,
	}
	if s.Disk != nil {
		out.Disk = &diskResponse{TotalBytes: s.Disk.TotalBytes, FreeBytes: s.Disk.FreeBytes}
	}
	if s.Storage != nil {
		out.Storage = &storageStatus{Backend: s.Storage.Backend, PendingObjects: s.Storage.Pending}
	}
	return out
}
