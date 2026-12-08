package config

import (
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"runtime"
	"strings"
	"time"
)

var Version = "dev"

const (
	HTTPAddr                   = ":8080"
	APIPrefix                  = "/api/v1"
	ReadHeaderTimeout          = 10 * time.Second
	ReadTimeout                = 60 * time.Second
	IdleTimeout                = 120 * time.Second
	ShutdownTimeout            = 30 * time.Second
	MaxJSONBodyBytes           = 1 << 20
	MaxImportBodyBytes         = 10 << 20
	DefaultPageLimit           = 20
	MaxPageLimit               = 100
	SessionCookieName          = "pjj_session"
	CSRFCookieName             = "pjj_csrf"
	CSRFHeaderName             = "X-CSRF-Token"
	IdempotencyHeaderName      = "Idempotency-Key"
	ServerTimeHeaderName       = "X-Server-Time"
	RequestIDHeaderName        = "X-Request-ID"
	SessionTokenBytes          = 32
	CSRFTokenBytes             = 32
	SessionTouchInterval       = time.Minute
	SettingsChannel            = "settings:changed"
	NotificationChannel        = "notifications:created"
	RestoreChannel             = "system:restored"
	SettingsSnapshotKey        = "settings:snapshot"
	SettingsLocalTTL           = 30 * time.Second
	S3DefaultRegion            = "garage"
	S3ExternalDefaultRegion    = "us-east-1"
	PresignTTL                 = 5 * time.Minute
	DatabaseMaxConns           = 40
	DatabaseMinConns           = 4
	DatabaseConnLifetime       = 30 * time.Minute
	DatabaseConnJitter         = 5 * time.Minute
	DatabaseConnIdleTime       = 5 * time.Minute
	DatabaseHealthCheck        = 30 * time.Second
	NoStatementTimeout         = time.Duration(0)
	SSEHeartbeat               = 25 * time.Second
	ServerTimeSyncPeriod       = 30 * time.Second
	MaxIdempotencyKeyLen       = 128
	TemporaryPasswordLen       = 8
	ResetTokenBytes            = 32
	MasterKeyBytes             = 32
	JobMaxAttempts             = 10
	WorkerConcurrency          = 20
	ExportTTL                  = 24 * time.Hour
	MaxNameLen                 = 120
	MaxCodeLen                 = 16
	MaxEmailLen                = 254
	MinPhoneLen                = 10
	MaxPhoneLen                = 15
	MaxIdentifierLen           = 32
	MaxImportRows              = 3000
	MaxImportErrorsShown       = 200
	ImportJobRetention         = 7 * 24 * time.Hour
	OrphanFileTTL              = 24 * time.Hour
	MaxUploadBodyBytes         = 210 << 20
	OrphanFileBatch            = 200
	OrphanClaimGrace           = OrphanFileTTL - time.Hour
	FilePurgeBudget            = 5 * time.Minute
	StalePurgingAfter          = time.Hour
	ObjectMigrationBatch       = 100
	ObjectMigrationBudget      = 10 * time.Minute
	ObjectMigrationCheck       = time.Hour
	ObjectMigrationDelay       = 30 * time.Second
	ObjectReconcileTimeout     = time.Hour
	ObjectReconcileGrace       = 48 * time.Hour
	ObjectReconcileBatch       = 500
	ObjectReconcileEvery       = 7 * 24 * time.Hour
	SubmissionRetentionBatch   = 500
	UploadReadTimeout          = 15 * time.Minute
	ImageEncodeSlots           = 2
	HashMemoryBudgetKiB        = 256 << 10
	MaxArgonMemoryKiB          = 64 << 10
	QueueCritical              = "critical"
	QueuePush                  = "push"
	CriticalConcurrency        = 10
	PushConcurrency            = 10
	LongJobTimeout             = 15 * time.Minute
	StuckImportAfter           = 2 * LongJobTimeout
	APIStatementTimeout        = 15 * time.Second
	WorkerStatementTimeout     = 15 * time.Minute
	BackupSpaceFactor          = 1.2
	FailedBackupRetention      = 90 * 24 * time.Hour
	MaxImagePixels             = 50_000_000
	MimeSniffBytes             = 64 << 10
	MaxFileNameLen             = 120
	MaxRichTextLen             = 200_000
	MaxURLLen                  = 2048
	MaxAttachments             = 20
	AttendanceFinalizeBatch    = 100
	MaxNoteLen                 = 500
	MaxFeedbackLen             = 5000
	MaxAssignmentScore         = 1000
	MaxImageRenderBytes        = 20 << 20
	RenderJPEGQuality          = 85
	LetterheadPixels           = 400
	MaxQuestionWeight          = 100
	MinQuestionOptions         = 2
	MaxQuestionOptions         = 6
	MaxQuestionTags            = 10
	MaxTagLen                  = 40
	MaxImportQuestions         = 200
	MaxImportTextBytes         = 512 << 10
	MaxExportQuestions         = 5000
	ExportPageSize             = 500
	MaxExportAccounts          = 10000
	MaxQuizMinutes             = 600
	MaxQuizAttempts            = 20
	MaxQuizQuestions           = 200
	MaxPackageRules            = 10
	MaxMessageLen              = 10_000
	MaxAnnouncementTargets     = 100
	PushTTL                    = 24 * time.Hour
	PushMaxFailures            = 5
	MaxPushEndpointLen         = 1024
	NotificationBufferSize     = 16
	DigestItems                = 10
	DigestWindow               = 7 * 24 * time.Hour
	DigestWeekday              = time.Monday
	DigestHour                 = 7
	DigestLockTTL              = 8 * 24 * time.Hour
	AssignmentReminderLead     = 24 * time.Hour
	MaxMarkReadIDs             = 200
	MaxExtendMinutes           = 240
	MaxEventMetaBytes          = 2048
	ViolationDebounce          = 3 * time.Second
	MonitorInterval            = 3 * time.Second
	AttemptSweepBatch          = 200
	OpaqueOptionBytes          = 9
	MaxViolationLimit          = 50
	DiscriminationGroupPct     = 27
	JobSchema                  = "river"
	BackupFilePrefix           = "pjj-backup-"
	BackupFileExtension        = ".pjjbak"
	BackupTimeLayout           = "20060102-150405"
	BackupChunkBytes           = 1 << 20
	BackupScheduleCheck        = 5 * time.Minute
	BackupScheduleWindow       = 24 * time.Hour
	BackupReminderCheck        = 24 * time.Hour
	CertificateWarning         = 3 * 24 * time.Hour
	BackupJobAttempts          = 3
	BackupJobTimeout           = 6 * time.Hour
	PGDumpBinary               = "pg_dump"
	PGRestoreBinary            = "pg_restore"
	PSQLBinary                 = "psql"
	CertificateProbeAddr       = "caddy:443"
	CertificateProbeTimeout    = 3 * time.Second
	BrandingIconPrefix         = "/branding/icons/"
	BrandingIconSuffix         = ".png"
	IconContentType            = "image/png"
	IconCacheEntries           = 16
	ManifestContentType        = "application/manifest+json"
	ManifestLang               = "id"
	ManifestDisplay            = "standalone"
	ManifestBackground         = "#f6f3ea"
	ManifestIconPurpose        = "any"
	SessionRevokedMarkerSlack  = 5 * time.Minute
	StreamSessionCheckInterval = 2 * time.Minute
	ExternalEndpointTimeout    = 10 * time.Second
)

var PWAIconSizes = []int{192, 512}

func HashConcurrency(memoryKiB int) int {
	slots := runtime.GOMAXPROCS(0)
	if memoryKiB > 0 {
		slots = min(slots, HashMemoryBudgetKiB/memoryKiB)
	}
	return max(1, slots)
}

type S3 struct {
	Endpoint  string
	AccessKey string
	SecretKey string
	Bucket    string
}

type Config struct {
	PublicHost  string
	DatabaseURL string
	RedisURL    string
	S3          S3
	MasterKey   []byte
	BackupDir   string
}

func (c Config) PublicOrigin() string {
	if strings.HasPrefix(c.PublicHost, "http://") || strings.HasPrefix(c.PublicHost, "https://") {
		return strings.TrimRight(c.PublicHost, "/")
	}
	return "https://" + c.PublicHost
}

func Load() (Config, error) {
	var missing []string
	read := func(name string) string {
		value := strings.TrimSpace(os.Getenv(name))
		if value == "" {
			missing = append(missing, name)
		}
		return value
	}
	cfg := Config{
		PublicHost:  read("APP_PUBLIC_HOST"),
		DatabaseURL: read("DATABASE_URL"),
		RedisURL:    read("REDIS_URL"),
		S3: S3{
			Endpoint:  read("S3_ENDPOINT"),
			AccessKey: read("S3_ACCESS_KEY"),
			SecretKey: read("S3_SECRET_KEY"),
			Bucket:    read("S3_BUCKET"),
		},
		BackupDir: read("BACKUP_DIR"),
	}
	rawKey := read("APP_MASTER_KEY")
	if len(missing) > 0 {
		return Config{}, fmt.Errorf("missing environment variables: %s", strings.Join(missing, ", "))
	}
	key, err := DecodeMasterKey(rawKey)
	if err != nil {
		return Config{}, err
	}
	cfg.MasterKey = key
	return cfg, nil
}

func LoadDatabaseOnly() (Config, error) {
	url := strings.TrimSpace(os.Getenv("DATABASE_URL"))
	if url == "" {
		return Config{}, errors.New("missing environment variable: DATABASE_URL")
	}
	return Config{DatabaseURL: url}, nil
}

func DecodeMasterKey(raw string) ([]byte, error) {
	key, err := base64.StdEncoding.DecodeString(raw)
	if err != nil {
		return nil, fmt.Errorf("APP_MASTER_KEY must be base64: %w", err)
	}
	if len(key) != MasterKeyBytes {
		return nil, fmt.Errorf("APP_MASTER_KEY must decode to %d bytes", MasterKeyBytes)
	}
	return key, nil
}

var PushServiceHosts = []string{"fcm.googleapis.com", "push.services.mozilla.com", "push.apple.com", "notify.windows.com"}
