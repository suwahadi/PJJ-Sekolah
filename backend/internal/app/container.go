package app

import (
	"context"
	"log/slog"
	"time"

	"github.com/google/uuid"

	"pjj/internal/modules/academic"
	"pjj/internal/modules/announcement"
	"pjj/internal/modules/assignment"
	"pjj/internal/modules/attendance"
	"pjj/internal/modules/audit"
	"pjj/internal/modules/auth"
	"pjj/internal/modules/backup"
	"pjj/internal/modules/classroom"
	"pjj/internal/modules/discussion"
	"pjj/internal/modules/grading"
	"pjj/internal/modules/material"
	"pjj/internal/modules/notification"
	"pjj/internal/modules/questionbank"
	"pjj/internal/modules/quiz"
	"pjj/internal/modules/report"
	"pjj/internal/modules/schedule"
	"pjj/internal/modules/setting"
	"pjj/internal/modules/upload"
	"pjj/internal/modules/user"
	"pjj/internal/platform/access"
	"pjj/internal/platform/cache"
	"pjj/internal/platform/clock"
	"pjj/internal/platform/config"
	"pjj/internal/platform/crypto"
	"pjj/internal/platform/database"
	"pjj/internal/platform/jobs"
	"pjj/internal/platform/mailer"
	"pjj/internal/platform/push"
	"pjj/internal/platform/storage"
)

type Container struct {
	Config        config.Config
	Logger        *slog.Logger
	Clock         clock.Clock
	DB            *database.DB
	Cache         *cache.Cache
	Keyring       *crypto.Keyring
	Jobs          jobs.Enqueuer
	Storage       *storage.Manager
	Mailer        *mailer.Mailer
	Audit         *audit.Service
	Settings      *setting.Service
	Auth          *auth.Service
	Users         *user.Service
	Academic      *academic.Service
	Classrooms    *classroom.Service
	Uploads       *upload.Service
	Materials     *material.Service
	Schedules     *schedule.Service
	Attendance    *attendance.Service
	Assignments   *assignment.Service
	Grading       *grading.Service
	Questions     *questionbank.Service
	Quizzes       *quiz.Service
	Announcements *announcement.Service
	Discussions   *discussion.Service
	Notifications *notification.Service
	Hub           *notification.Hub
	Reports       *report.Service
	Backups       *backup.Service
	Branding      *setting.Branding
	fileStore     upload.Store
	pushSender    notification.Sender
	dumper        backup.Database
	certificates  func(ctx context.Context) (*time.Time, error)
}

func NewContainer(ctx context.Context, cfg config.Config, logger *slog.Logger, statementTimeout time.Duration) (*Container, error) {
	db, err := database.Open(ctx, cfg.DatabaseURL, statementTimeout)
	if err != nil {
		return nil, err
	}
	redisCache, err := cache.Open(ctx, cfg.RedisURL)
	if err != nil {
		db.Close()
		return nil, err
	}
	keyring, err := crypto.NewKeyring(cfg.MasterKey)
	if err != nil {
		db.Close()
		_ = redisCache.Close()
		return nil, err
	}
	inserter, err := jobs.NewInserter(db, logger)
	if err != nil {
		db.Close()
		_ = redisCache.Close()
		return nil, err
	}
	return Assemble(Parts{
		Config: cfg, Logger: logger, Clock: clock.System{}, DB: db, Cache: redisCache, Keyring: keyring, Jobs: inserter,
	}), nil
}

type Parts struct {
	Config       config.Config
	Logger       *slog.Logger
	Clock        clock.Clock
	DB           *database.DB
	Cache        *cache.Cache
	Keyring      *crypto.Keyring
	Jobs         jobs.Enqueuer
	Store        upload.Store
	Push         notification.Sender
	Database     backup.Database
	Certificates func(ctx context.Context) (*time.Time, error)
}

func Assemble(p Parts) *Container {
	c := &Container{
		Config: p.Config, Logger: p.Logger, Clock: p.Clock, DB: p.DB, Cache: p.Cache, Keyring: p.Keyring, Jobs: p.Jobs,
		fileStore: p.Store, pushSender: p.Push, dumper: p.Database, certificates: p.Certificates,
	}
	c.build()
	return c
}

func (c *Container) build() {
	c.Audit = audit.NewService(audit.NewRepository(c.DB), c.Clock)
	c.Settings = setting.NewService(setting.NewRepository(c.DB), c.DB, c.Cache, c.Keyring, c.Clock, c.Audit, c.Logger)
	c.Storage = storage.NewManager(c.Config, storageSource{settings: c.Settings})
	c.Settings.RegisterCheck(setting.GroupStorage, checkStorage)
	c.Mailer = mailer.New(mailSource{settings: c.Settings})
	c.Auth = auth.NewService(auth.Deps{
		Repo: auth.NewRepository(c.DB), DB: c.DB, Cache: c.Cache, Settings: c.Settings,
		Hasher: crypto.NewHasher(config.HashConcurrency(config.MaxArgonMemoryKiB)), Clock: c.Clock, Audit: c.Audit, Jobs: c.Jobs,
		Sealer: c.Keyring, Logger: c.Logger, PublicOrigin: c.Config.PublicOrigin(),
	})
	teachers := &teacherDirectory{}
	c.Academic = academic.NewService(academic.Deps{
		Repo: academic.NewRepository(c.DB), DB: c.DB, Settings: c.Settings, Clock: c.Clock, Audit: c.Audit,
		Teachers: teachers,
	})
	c.Users = user.NewService(user.Deps{
		Repo: user.NewRepository(c.DB), DB: c.DB, Credentials: c.Auth, Academic: c.Academic, Settings: c.Settings,
		Sealer: c.Keyring, Audit: c.Audit, Jobs: c.Jobs, Clock: c.Clock,
	})
	teachers.users = c.Users
	c.Classrooms = classroom.NewService(classroom.Deps{
		Repo: classroom.NewRepository(c.DB), DB: c.DB, Academic: c.Academic, Teachers: c.Users,
		Settings: c.Settings, Clock: c.Clock,
	})
	c.buildNotifications()
	c.buildLearning()
	c.registerNotices()
	c.buildReports()
	c.buildBackups()
}

func (c *Container) buildBackups() {
	if c.dumper == nil {
		c.dumper = backup.NewPostgres(c.Config.DatabaseURL)
	}
	if c.certificates == nil {
		c.certificates = backup.ProbeCertificate(config.CertificateProbeAddr, c.Config.PublicHost)
	}
	c.Backups = backup.NewService(backup.Deps{
		Repo: backup.NewRepository(c.DB), DB: c.DB, Database: c.dumper, Objects: c.Uploads, Keys: c.Keyring, Settings: c.Settings,
		Cache: c.Cache, Passwords: c.Auth, Admins: c.Users, Notifier: c.Notifications, Audit: c.Audit, Jobs: c.Jobs,
		Clock: c.Clock, Logger: c.Logger, Dir: c.Config.BackupDir, Certificates: c.certificates,
		Migrate: func(ctx context.Context) error { return c.DB.MigrateUp(ctx, c.Logger) },
	})
	c.Notifications.Register(notification.TopicBackupFailed, c.Backups.FailureTarget)
	c.Notifications.Register(notification.TopicBackupReminder, c.Backups.ReminderTarget)
}

func (c *Container) buildReports() {
	c.Reports = report.NewService(report.Deps{
		Repo: report.NewRepository(c.DB), Classrooms: c.Classrooms, Academic: c.Academic, Grades: c.Grading, Credentials: c.Users,
		Settings: c.Settings, Audit: c.Audit, Printouts: printouts{settings: c.Settings, uploads: c.Uploads, logger: c.Logger},
		Clock: c.Clock, Origin: c.Config.PublicOrigin(),
	})
}

func (c *Container) buildNotifications() {
	if c.pushSender == nil {
		c.pushSender = push.NewSender(nil)
	}
	c.Hub = notification.NewHub(c.Cache, c.Logger)
	c.Notifications = notification.NewService(notification.Deps{
		Repo: notification.NewRepository(c.DB), DB: c.DB, Classrooms: c.Classrooms, Settings: c.Settings, Jobs: c.Jobs,
		Publisher: c.Cache, Sender: c.pushSender, Clock: c.Clock, Logger: c.Logger, Origin: c.Config.PublicOrigin(),
	})
}

func (c *Container) registerNotices() {
	c.Notifications.Register(notification.TopicMaterial, c.Materials.NotificationTarget)
	c.Notifications.Register(notification.TopicAssignment, c.Assignments.NotificationTarget)
	c.Notifications.Register(notification.TopicAssignmentDue, c.Assignments.ReminderTarget)
	c.Notifications.Register(notification.TopicSubmissionGrade, c.Assignments.GradeTarget)
	c.Notifications.Register(notification.TopicAttemptGrade, c.Quizzes.GradeTarget)
	c.Notifications.Register(notification.TopicAttendance, c.Attendance.NotificationTarget)
	c.Notifications.Register(notification.TopicAnnouncement, c.Announcements.NotificationTarget)
}

func (c *Container) buildLearning() {
	if c.fileStore == nil {
		c.fileStore = c.Storage
	}
	c.Uploads = upload.NewService(upload.Deps{
		Repo: upload.NewRepository(c.DB), Store: c.fileStore, Settings: c.Settings, Limiter: c.Cache, Clock: c.Clock,
		Logger: c.Logger,
	})
	c.Settings.RegisterChange(setting.GroupStorage, c.scheduleObjectMigration)
	c.Grading = grading.NewService(grading.Deps{
		Repo: grading.NewRepository(c.DB), DB: c.DB, Classrooms: c.Classrooms, Academic: c.Academic, Settings: c.Settings,
		Audit: c.Audit, Jobs: c.Jobs, Printouts: printouts{settings: c.Settings, uploads: c.Uploads, logger: c.Logger},
		Clock: c.Clock,
	})
	c.Materials = material.NewService(material.Deps{
		Repo: material.NewRepository(c.DB), DB: c.DB, Classrooms: c.Classrooms, Uploads: c.Uploads, Notifier: c.Notifications, Clock: c.Clock,
	})
	c.Schedules = schedule.NewService(schedule.Deps{
		Repo: schedule.NewRepository(c.DB), DB: c.DB, Classrooms: c.Classrooms, Academic: c.Academic,
		Settings: c.Settings, Clock: c.Clock,
	})
	c.Attendance = attendance.NewService(attendance.Deps{
		Repo: attendance.NewRepository(c.DB), DB: c.DB, Classrooms: c.Classrooms, Meetings: c.Materials, Locks: c.Grading,
		Notifier: c.Notifications,
		Settings: c.Settings, Audit: c.Audit, Clock: c.Clock,
	})
	c.Assignments = assignment.NewService(assignment.Deps{
		Repo: assignment.NewRepository(c.DB), DB: c.DB, Classrooms: c.Classrooms, Uploads: c.Uploads, Locks: c.Grading,
		Notifier: c.Notifications,
		Settings: c.Settings, Audit: c.Audit, Clock: c.Clock,
	})
	c.Branding = setting.NewBranding(c.Settings, c.Uploads, c.Logger)
	c.Settings.SetFileClaimer(func(ctx context.Context, actor access.Actor, ids []uuid.UUID) error {
		_, err := c.Uploads.Claim(ctx, actor, upload.PurposeBranding, ids)
		return err
	})
	c.Uploads.RegisterAccess(upload.PurposeMaterial, c.Materials.FileAccess)
	c.Uploads.RegisterAccess(upload.PurposeAssignment, c.Assignments.AttachmentAccess)
	c.Uploads.RegisterAccess(upload.PurposeSubmission, c.Assignments.SubmissionAccess)
	c.buildAssessment()
	c.buildCommunication()
}

func (c *Container) buildAssessment() {
	c.Questions = questionbank.NewService(questionbank.Deps{
		Repo: questionbank.NewRepository(c.DB), DB: c.DB, Teachers: c.Classrooms, Uploads: c.Uploads, Clock: c.Clock,
	})
	c.Quizzes = quiz.NewService(quiz.Deps{
		Repo: quiz.NewRepository(c.DB), DB: c.DB, Classrooms: c.Classrooms, Questions: c.Questions,
		Settings: c.Settings, Limiter: c.Cache, Audit: c.Audit, Jobs: c.Jobs, Clock: c.Clock, Locks: c.Grading,
		Notifier: c.Notifications,
	})
	c.Uploads.RegisterAccess(upload.PurposeQuestion, anyAccess(c.Quizzes.AttemptFileAccess, c.Questions.StaffFileAccess))
}

func (c *Container) buildCommunication() {
	c.Announcements = announcement.NewService(announcement.Deps{
		Repo: announcement.NewRepository(c.DB), DB: c.DB, Classrooms: c.Classrooms, Academic: c.Academic, Users: c.Users,
		Notifier: c.Notifications, Clock: c.Clock,
	})
	c.Discussions = discussion.NewService(discussion.Deps{
		Repo: discussion.NewRepository(c.DB), Classrooms: c.Classrooms, Clock: c.Clock,
	})
}

func (c *Container) Close() {
	_ = c.Cache.Close()
	c.DB.Close()
}

func (c *Container) scheduleObjectMigration(ctx context.Context) error {
	opts := upload.MigrateObjectsArgs{}.InsertOpts()
	opts.ScheduledAt = c.Clock.Now().Add(config.ObjectMigrationDelay)
	return c.Jobs.Enqueue(ctx, upload.MigrateObjectsArgs{}, &opts)
}
