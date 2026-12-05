package setting

import (
	"regexp"

	"pjj/internal/platform/config"
)

const (
	GroupBranding   = "branding"
	GroupSchool     = "school"
	GroupAcademic   = "academic"
	GroupGrading    = "grading"
	GroupAuth       = "auth"
	GroupSchedule   = "schedule"
	GroupAttendance = "attendance"
	GroupExam       = "exam"
	GroupUpload     = "upload"
	GroupMail       = "mail"
	GroupNotify     = "notify"
	GroupRisk       = "risk"
	GroupBackup     = "backup"
	GroupRetention  = "retention"
	GroupSystem     = "system"
	GroupStorage    = "storage"
	GroupRateLimit  = "ratelimit"
)

const (
	KeyAppName                  = "branding.app_name"
	KeyLogo                     = "branding.logo"
	KeyPWAIcon                  = "branding.pwa_icon"
	KeyPrimaryColor             = "branding.primary_color"
	KeySchoolName               = "school.name"
	KeySchoolNPSN               = "school.npsn"
	KeySchoolAddress            = "school.address"
	KeySchoolLetterhead         = "school.letterhead"
	KeyPrincipalName            = "school.principal_name"
	KeyPrincipalNIP             = "school.principal_nip"
	KeyAcademicLevel            = "academic.level"
	KeyTimezone                 = "academic.timezone"
	KeyThresholdLabel           = "grading.threshold_label"
	KeyThresholdValue           = "grading.threshold_value"
	KeyDefaultWeights           = "grading.default_weights"
	KeyMaxDevicesStudent        = "auth.max_devices.student"
	KeyMaxDevicesTeacher        = "auth.max_devices.teacher"
	KeyMaxDevicesAdmin          = "auth.max_devices.admin"
	KeyPasswordMinLength        = "auth.password_min_length"
	KeyLockoutAttempts          = "auth.lockout_attempts"
	KeyLockoutMinutes           = "auth.lockout_minutes"
	KeyLockoutGlobalPerHour     = "auth.lockout_global_per_hour"
	KeySessionIdleMinutes       = "auth.session_idle_minutes"
	KeySessionAbsoluteDays      = "auth.session_absolute_days"
	KeyArgonMemoryKiB           = "auth.argon2_memory_kib"
	KeyArgonIterations          = "auth.argon2_iterations"
	KeyArgonParallelism         = "auth.argon2_parallelism"
	KeyResetTokenMinutes        = "auth.reset_token_minutes"
	KeyJoinLeadMinutes          = "schedule.join_lead_minutes"
	KeyAttendanceOpenMinutes    = "attendance.default_open_minutes"
	KeyViolationLimit           = "exam.violation_limit"
	KeyCountDevtools            = "exam.count_devtools"
	KeyTimerRunsWhenLocked      = "exam.timer_runs_when_locked"
	KeySubmitGraceSeconds       = "exam.submit_grace_seconds"
	KeyRequireFullscreen        = "exam.require_fullscreen"
	KeyWatermark                = "exam.watermark"
	KeyBlockCopy                = "exam.block_copy"
	KeyAllowedTypes             = "upload.allowed_types"
	KeyMaxMBDocument            = "upload.max_mb.document"
	KeyMaxMBImage               = "upload.max_mb.image"
	KeyMaxMBAudio               = "upload.max_mb.audio"
	KeyImageMaxPx               = "upload.image_max_px"
	KeyImageQuality             = "upload.image_quality"
	KeyMaxFilesPerSubmission    = "upload.max_files_per_submission"
	KeyMaxPendingUploads        = "upload.max_pending_per_user"
	KeyMailProvider             = "mail.provider"
	KeyMailSMTPHost             = "mail.smtp.host"
	KeyMailSMTPPort             = "mail.smtp.port"
	KeyMailSMTPUsername         = "mail.smtp.username"
	KeyMailSMTPPassword         = "mail.smtp.password"
	KeyMailSMTPSecurity         = "mail.smtp.security"
	KeyMailBrevoAPIKey          = "mail.brevo.api_key"
	KeyMailFrom                 = "mail.from"
	KeyPushEnabled              = "notify.push.enabled"
	KeyNotifyEvents             = "notify.events"
	KeyWeeklyDigest             = "notify.weekly_digest"
	KeyVAPIDPublicKey           = "notify.vapid.public_key"
	KeyVAPIDPrivateKey          = "notify.vapid.private_key"
	KeyRiskAbsentStreak         = "risk.absent_streak"
	KeyRiskPendingAssignments   = "risk.pending_assignments"
	KeyBackupEnabled            = "backup.enabled"
	KeyBackupFrequency          = "backup.frequency"
	KeyBackupWeekday            = "backup.weekday"
	KeyBackupTime               = "backup.time"
	KeyBackupRetentionCount     = "backup.retention_count"
	KeyBackupIncludeFiles       = "backup.include_files"
	KeyBackupReminderDays       = "backup.download_reminder_days"
	KeyRetentionAuditDays       = "retention.audit_days"
	KeyRetentionExamLogDays     = "retention.exam_log_days"
	KeyRetentionNotifyDays      = "retention.notification_days"
	KeyRetentionDetachedDays    = "retention.detached_file_days"
	KeyRetentionSubmissionYears = "retention.submission_file_years"
	KeyMaintenanceMode          = "system.maintenance_mode"
	KeyMaintenanceMessage       = "system.maintenance_message"
	KeyCanonicalOrigin          = "system.canonical_origin"
	KeyStorageDriver            = "storage.driver"
	KeyStorageEndpoint          = "storage.external.endpoint"
	KeyStorageRegion            = "storage.external.region"
	KeyStorageBucket            = "storage.external.bucket"
	KeyStorageAccessKey         = "storage.external.access_key"
	KeyStorageSecretKey         = "storage.external.secret_key"
	KeyRateLoginPerIP           = "ratelimit.login_per_ip_per_minute"
	KeyRateResetPerIP           = "ratelimit.reset_per_ip_per_hour"
	KeyRateResetPerAccount      = "ratelimit.reset_per_account_per_hour"
	KeyRateAnswersPerMinute     = "ratelimit.answers_per_minute"
	KeyRateUploadsPerMinute     = "ratelimit.uploads_per_minute"
	KeyRateEventsPerMinute      = "ratelimit.exam_events_per_minute"
)

const (
	LevelSD  = "sd"
	LevelSMP = "smp"
	LevelSMA = "sma"
	LevelSMK = "smk"

	StorageGarage   = "garage"
	StorageExternal = "external"

	MailSMTP  = "smtp"
	MailBrevo = "brevo"

	SMTPStartTLS = "starttls"
	SMTPTLS      = "tls"
	SMTPNone     = "none"

	FrequencyDaily  = "daily"
	FrequencyWeekly = "weekly"

	EventMaterialPublished   = "material_published"
	EventAssignmentPublished = "assignment_published"
	EventAssignmentDue       = "assignment_due"
	EventGradeReleased       = "grade_released"
	EventAnnouncement        = "announcement"
	EventAttendanceOpened    = "attendance_opened"
)

var (
	Weekdays      = []string{"monday", "tuesday", "wednesday", "thursday", "friday", "saturday", "sunday"}
	NotifyEvents  = []string{EventMaterialPublished, EventAssignmentPublished, EventAssignmentDue, EventGradeReleased, EventAnnouncement, EventAttendanceOpened}
	UploadTypes   = []string{"pdf", "docx", "xlsx", "pptx", "jpg", "png", "webp", "mp3", "m4a"}
	RetiredTypes  = []string{"doc", "xls", "ppt"}
	colorPattern  = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)
	clockPattern  = regexp.MustCompile(`^([01][0-9]|2[0-3]):[0-5][0-9]$`)
	originPattern = regexp.MustCompile(`^https://[a-zA-Z0-9.-]+(:[0-9]{1,5})?$`)
	emailPattern  = regexp.MustCompile(`^[^@\s]+@[^@\s]+\.[^@\s]+$`)
	hostPattern   = regexp.MustCompile(`^[a-zA-Z0-9.-]+$`)
	urlPattern    = regexp.MustCompile(`^https://[a-zA-Z0-9.-]+(:[0-9]{1,5})?(/.*)?$`)
)

func intDef(key, group string, def, minValue, maxValue int) Definition {
	return Definition{Key: key, Group: group, Kind: KindInt, Default: def, Min: minValue, Max: maxValue}
}

func boolDef(key, group string, def bool) Definition {
	return Definition{Key: key, Group: group, Kind: KindBool, Default: def}
}

func stringDef(key, group string, def string, maxLen int) Definition {
	return Definition{Key: key, Group: group, Kind: KindString, Default: def, MaxLen: maxLen}
}

func enumDef(key, group, def string, options ...string) Definition {
	return Definition{Key: key, Group: group, Kind: KindEnum, Default: def, Options: options}
}

func secretDef(key, group string) Definition {
	return Definition{Key: key, Group: group, Kind: KindSecret, Default: "", MaxLen: 512}
}

func FileKeys() []string {
	var keys []string
	for _, def := range catalog {
		if def.Kind == KindFile {
			keys = append(keys, def.Key)
		}
	}
	return keys
}

func fileDef(key, group string) Definition {
	return Definition{Key: key, Group: group, Kind: KindFile, Default: ""}
}

func patterned(def Definition, pattern *regexp.Regexp) Definition {
	def.Pattern = pattern
	return def
}

func public(def Definition) Definition {
	def.Public = true
	return def
}

func readOnly(def Definition) Definition {
	def.ReadOnly = true
	return def
}

var catalog = []Definition{
	public(stringDef(KeyAppName, GroupBranding, "PJJ Sekolah", 60)),
	public(fileDef(KeyLogo, GroupBranding)),
	public(fileDef(KeyPWAIcon, GroupBranding)),
	public(patterned(stringDef(KeyPrimaryColor, GroupBranding, "#12403c", 7), colorPattern)),

	public(stringDef(KeySchoolName, GroupSchool, "", 120)),
	stringDef(KeySchoolNPSN, GroupSchool, "", 16),
	stringDef(KeySchoolAddress, GroupSchool, "", 255),
	fileDef(KeySchoolLetterhead, GroupSchool),
	stringDef(KeyPrincipalName, GroupSchool, "", 120),
	stringDef(KeyPrincipalNIP, GroupSchool, "", 32),

	public(enumDef(KeyAcademicLevel, GroupAcademic, LevelSMP, LevelSD, LevelSMP, LevelSMA, LevelSMK)),
	public(enumDef(KeyTimezone, GroupAcademic, "Asia/Jakarta", "Asia/Jakarta", "Asia/Makassar", "Asia/Jayapura")),

	stringDef(KeyThresholdLabel, GroupGrading, "KKTP", 16),
	intDef(KeyThresholdValue, GroupGrading, 75, 0, 100),
	{Key: KeyDefaultWeights, Group: GroupGrading, Kind: KindWeights, Default: Weights{Assignment: 40, Quiz: 40, Attendance: 20}},

	intDef(KeyMaxDevicesStudent, GroupAuth, 1, 0, 20),
	intDef(KeyMaxDevicesTeacher, GroupAuth, 3, 0, 20),
	intDef(KeyMaxDevicesAdmin, GroupAuth, 2, 0, 20),
	intDef(KeyPasswordMinLength, GroupAuth, 8, 6, 64),
	intDef(KeyLockoutAttempts, GroupAuth, 5, 1, 50),
	intDef(KeyLockoutMinutes, GroupAuth, 15, 1, 1440),
	intDef(KeyLockoutGlobalPerHour, GroupAuth, 50, 5, 1000),
	intDef(KeySessionIdleMinutes, GroupAuth, 120, 5, 10080),
	intDef(KeySessionAbsoluteDays, GroupAuth, 30, 1, 365),
	intDef(KeyArgonMemoryKiB, GroupAuth, 19456, 8192, config.MaxArgonMemoryKiB),
	intDef(KeyArgonIterations, GroupAuth, 2, 1, 10),
	intDef(KeyArgonParallelism, GroupAuth, 1, 1, 8),
	intDef(KeyResetTokenMinutes, GroupAuth, 30, 5, 1440),

	intDef(KeyJoinLeadMinutes, GroupSchedule, 10, 0, 120),
	intDef(KeyAttendanceOpenMinutes, GroupAttendance, 60, 5, 1440),

	intDef(KeyViolationLimit, GroupExam, 3, 1, 50),
	boolDef(KeyCountDevtools, GroupExam, false),
	boolDef(KeyTimerRunsWhenLocked, GroupExam, true),
	intDef(KeySubmitGraceSeconds, GroupExam, 30, 0, 600),
	boolDef(KeyRequireFullscreen, GroupExam, true),
	boolDef(KeyWatermark, GroupExam, true),
	boolDef(KeyBlockCopy, GroupExam, true),

	{Key: KeyAllowedTypes, Group: GroupUpload, Kind: KindList, Options: UploadTypes, Retired: RetiredTypes,
		Default: []string{"pdf", "docx", "xlsx", "pptx", "jpg", "png", "webp", "mp3", "m4a"}},
	intDef(KeyMaxMBDocument, GroupUpload, 10, 1, 200),
	intDef(KeyMaxMBImage, GroupUpload, 5, 1, 50),
	intDef(KeyMaxMBAudio, GroupUpload, 10, 1, 200),
	intDef(KeyImageMaxPx, GroupUpload, 1600, 320, 6000),
	intDef(KeyImageQuality, GroupUpload, 80, 30, 100),
	intDef(KeyMaxFilesPerSubmission, GroupUpload, 10, 1, 50),
	intDef(KeyMaxPendingUploads, GroupUpload, 50, 0, 1000),

	enumDef(KeyMailProvider, GroupMail, MailSMTP, MailSMTP, MailBrevo),
	patterned(stringDef(KeyMailSMTPHost, GroupMail, "", 255), hostPattern),
	intDef(KeyMailSMTPPort, GroupMail, 587, 1, 65535),
	stringDef(KeyMailSMTPUsername, GroupMail, "", 255),
	secretDef(KeyMailSMTPPassword, GroupMail),
	enumDef(KeyMailSMTPSecurity, GroupMail, SMTPStartTLS, SMTPStartTLS, SMTPTLS, SMTPNone),
	secretDef(KeyMailBrevoAPIKey, GroupMail),
	patterned(stringDef(KeyMailFrom, GroupMail, "", 255), emailPattern),

	public(boolDef(KeyPushEnabled, GroupNotify, true)),
	{Key: KeyNotifyEvents, Group: GroupNotify, Kind: KindList, Options: NotifyEvents, Default: NotifyEvents},
	boolDef(KeyWeeklyDigest, GroupNotify, false),
	public(readOnly(stringDef(KeyVAPIDPublicKey, GroupNotify, "", 256))),
	readOnly(secretDef(KeyVAPIDPrivateKey, GroupNotify)),

	intDef(KeyRiskAbsentStreak, GroupRisk, 3, 1, 30),
	intDef(KeyRiskPendingAssignments, GroupRisk, 3, 1, 50),

	boolDef(KeyBackupEnabled, GroupBackup, true),
	enumDef(KeyBackupFrequency, GroupBackup, FrequencyDaily, FrequencyDaily, FrequencyWeekly),
	enumDef(KeyBackupWeekday, GroupBackup, "sunday", Weekdays...),
	patterned(stringDef(KeyBackupTime, GroupBackup, "01:00", 5), clockPattern),
	intDef(KeyBackupRetentionCount, GroupBackup, 7, 1, 90),
	boolDef(KeyBackupIncludeFiles, GroupBackup, true),
	intDef(KeyBackupReminderDays, GroupBackup, 7, 1, 90),

	intDef(KeyRetentionAuditDays, GroupRetention, 730, 30, 3650),
	intDef(KeyRetentionExamLogDays, GroupRetention, 365, 30, 3650),
	intDef(KeyRetentionNotifyDays, GroupRetention, 90, 7, 3650),
	intDef(KeyRetentionDetachedDays, GroupRetention, 14, 7, 365),
	intDef(KeyRetentionSubmissionYears, GroupRetention, 0, 0, 10),

	public(boolDef(KeyMaintenanceMode, GroupSystem, false)),
	public(stringDef(KeyMaintenanceMessage, GroupSystem, "", 500)),
	patterned(stringDef(KeyCanonicalOrigin, GroupSystem, "", 255), originPattern),

	enumDef(KeyStorageDriver, GroupStorage, StorageGarage, StorageGarage, StorageExternal),
	patterned(stringDef(KeyStorageEndpoint, GroupStorage, "", 255), urlPattern),
	stringDef(KeyStorageRegion, GroupStorage, "", 64),
	stringDef(KeyStorageBucket, GroupStorage, "", 128),
	secretDef(KeyStorageAccessKey, GroupStorage),
	secretDef(KeyStorageSecretKey, GroupStorage),

	intDef(KeyRateLoginPerIP, GroupRateLimit, 120, 0, 100000),
	intDef(KeyRateResetPerIP, GroupRateLimit, 20, 0, 10000),
	intDef(KeyRateResetPerAccount, GroupRateLimit, 3, 1, 20),
	intDef(KeyRateAnswersPerMinute, GroupRateLimit, 120, 0, 10000),
	intDef(KeyRateUploadsPerMinute, GroupRateLimit, 20, 0, 1000),
	intDef(KeyRateEventsPerMinute, GroupRateLimit, 60, 0, 10000),
}

var (
	definitions = indexCatalog()
	groupOrder  = []string{
		GroupBranding, GroupSchool, GroupAcademic, GroupGrading, GroupAuth, GroupSchedule, GroupAttendance,
		GroupExam, GroupUpload, GroupMail, GroupNotify, GroupRisk, GroupBackup, GroupRetention, GroupSystem,
		GroupStorage, GroupRateLimit,
	}
)

func indexCatalog() map[string]Definition {
	index := make(map[string]Definition, len(catalog))
	for _, def := range catalog {
		if _, duplicate := index[def.Key]; duplicate {
			panic("setting: duplicate key " + def.Key)
		}
		index[def.Key] = def
	}
	return index
}

func Lookup(key string) (Definition, bool) {
	def, ok := definitions[key]
	return def, ok
}

func Catalog() []Definition {
	return catalog
}
