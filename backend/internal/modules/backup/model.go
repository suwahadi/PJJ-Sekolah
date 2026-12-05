package backup

import (
	"errors"
	"path/filepath"
	"time"

	"github.com/google/uuid"

	"pjj/internal/platform/database/query"
	"pjj/internal/platform/fault"
	"pjj/internal/platform/storage"
)

const (
	KindScheduled = "scheduled"
	KindManual    = "manual"

	StatusPending   = "pending"
	StatusRunning   = "running"
	StatusSucceeded = "succeeded"
	StatusFailed    = "failed"

	auditEntity         = "backup"
	auditActionCreate   = "backup.create"
	auditActionDownload = "backup.download"
	auditActionRestore  = "backup.restore"
	auditActionRestored = "backup.restored"

	failDump    = "backup.failed_dump"
	failObjects = "backup.failed_objects"
	failWrite   = "backup.failed_write"
	failRestore = "backup.failed_restore"
	failStale   = "backup.interrupted"

	partialSuffix = ".partial"
)

var (
	errBusy            = fault.New(fault.Conflict, "backup.busy")
	errAttemptsRunning = fault.New(fault.Conflict, "backup.attempts_running")
	errNotReady        = fault.New(fault.Conflict, "backup.not_ready")
	errFileMissing     = fault.New(fault.Conflict, "backup.file_missing")
	errNoDirectory     = fault.New(fault.Unavailable, "backup.directory_missing")
	errSchemaNewer     = fault.New(fault.Conflict, "backup.schema_newer")
	errChecksum        = fault.New(fault.Conflict, "backup.checksum_mismatch")
	errCorrupt         = fault.New(fault.Conflict, "backup.corrupt")
	errDiskFull        = fault.New(fault.Unavailable, "backup.disk_full")
	errObjectsMissing  = fault.New(fault.Conflict, "backup.objects_missing")
)

type Backup query.Backup

func (b Backup) Ready() bool {
	return b.Status == StatusSucceeded && b.FileName != nil && filepath.Base(*b.FileName) == *b.FileName
}

func (b Backup) Restoring() bool {
	return b.RestoreStatus != nil && (*b.RestoreStatus == StatusPending || *b.RestoreStatus == StatusRunning)
}

type Disk struct {
	TotalBytes uint64
	FreeBytes  uint64
}

type Status struct {
	Version             string
	SchemaVersion       int64
	LatestMigration     int64
	DatabaseBytes       int64
	Disk                *Disk
	BackupDirectory     bool
	LastBackup          *Backup
	LastSuccess         *Backup
	LastDownloadAt      *time.Time
	CertificateExpiry   *time.Time
	CertificateExpiring bool
	Maintenance         bool
	BackupEnabled       bool
	Storage             *storage.Migration
}

type stage struct {
	code string
	err  error
}

func (s *stage) Error() string { return s.code + ": " + s.err.Error() }

func (s *stage) Unwrap() error { return s.err }

func failAt(code string, err error) error {
	if err == nil {
		return nil
	}
	return &stage{code: code, err: err}
}

func failureCode(err error, fallback string) string {
	if e, ok := fault.As(err); ok {
		return e.Code
	}
	var at *stage
	if errors.As(err, &at) {
		return at.code
	}
	return fallback
}

type RestoreRequest struct {
	BackupID    uuid.UUID
	RequestedBy uuid.UUID
	Maintenance bool
}
