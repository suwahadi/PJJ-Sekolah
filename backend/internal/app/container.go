package app

import (
	"context"
	"log/slog"

	"pjj/internal/modules/audit"
	"pjj/internal/modules/auth"
	"pjj/internal/modules/setting"
	"pjj/internal/modules/user"
	"pjj/internal/platform/cache"
	"pjj/internal/platform/clock"
	"pjj/internal/platform/config"
	"pjj/internal/platform/crypto"
	"pjj/internal/platform/database"
	"pjj/internal/platform/jobs"
	"pjj/internal/platform/mailer"
	"pjj/internal/platform/storage"
)

type Container struct {
	Config   config.Config
	Logger   *slog.Logger
	Clock    clock.Clock
	DB       *database.DB
	Cache    *cache.Cache
	Keyring  *crypto.Keyring
	Jobs     *jobs.Client
	Storage  *storage.Manager
	Mailer   *mailer.Mailer
	Audit    *audit.Service
	Settings *setting.Service
	Auth     *auth.Service
	Users    *user.Service
}

func NewContainer(ctx context.Context, cfg config.Config, logger *slog.Logger) (*Container, error) {
	db, err := database.Open(ctx, cfg.DatabaseURL)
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
	c := &Container{
		Config: cfg, Logger: logger, Clock: clock.System{}, DB: db, Cache: redisCache, Keyring: keyring, Jobs: inserter,
	}
	c.build()
	return c, nil
}

func (c *Container) build() {
	c.Audit = audit.NewService(audit.NewRepository(c.DB), c.Clock)
	c.Settings = setting.NewService(setting.NewRepository(c.DB), c.DB, c.Cache, c.Keyring, c.Clock, c.Audit, c.Logger)
	c.Storage = storage.NewManager(c.Config, storageSource{settings: c.Settings})
	c.Settings.RegisterCheck(setting.GroupStorage, checkStorage)
	c.Mailer = mailer.New(mailSource{settings: c.Settings})
	c.Auth = auth.NewService(auth.Deps{
		Repo: auth.NewRepository(c.DB), DB: c.DB, Cache: c.Cache, Settings: c.Settings,
		Hasher: crypto.NewHasher(config.HashConcurrency()), Clock: c.Clock, Audit: c.Audit, Jobs: c.Jobs,
		Logger: c.Logger, PublicOrigin: c.Config.PublicOrigin(),
	})
	c.Users = user.NewService(user.NewRepository(c.DB), c.DB, c.Auth)
}

func (c *Container) Close() {
	_ = c.Cache.Close()
	c.DB.Close()
}
