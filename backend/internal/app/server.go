package app

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"time"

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
	"pjj/internal/platform/config"
	"pjj/internal/platform/fault"
	"pjj/internal/platform/httpx"
)

const writeTimeout = 120 * time.Second

var errMaintenance = fault.New(fault.Unavailable, "system.maintenance")

type routable interface {
	Routes(r *httpx.Router)
}

func (c *Container) Router() *httpx.Router {
	router := httpx.NewRouter(c.Auth, c.Logger)
	router.AddGate(c.maintenanceGate)
	router.Handle("GET /healthz", c.healthz, httpx.Public())
	router.Handle("GET /readyz", c.readyz, httpx.Public())
	for _, module := range c.routables() {
		module.Routes(router)
	}
	return router
}

func (c *Container) Handler() http.Handler {
	return httpx.Chain(c.Router().Mux(),
		httpx.WithRequestID,
		httpx.Recover(c.Logger),
		httpx.Logging(c.Logger),
		httpx.APIHeaders(c.Clock),
		c.canonicalRedirect,
	)
}

func (c *Container) routables() []routable {
	return []routable{
		setting.NewHandler(c.Settings),
		setting.NewBrandingHandler(c.Branding),
		audit.NewHandler(c.Audit),
		auth.NewHandler(c.Auth, c.Academic),
		academic.NewHandler(c.Academic),
		user.NewHandler(c.Users),
		classroom.NewHandler(c.Classrooms),
		upload.NewHandler(c.Uploads),
		material.NewHandler(c.Materials, c.Clock),
		schedule.NewHandler(c.Schedules),
		attendance.NewHandler(c.Attendance),
		assignment.NewHandler(c.Assignments, c.Clock),
		questionbank.NewHandler(c.Questions),
		quiz.NewHandler(c.Quizzes, c.Clock),
		grading.NewHandler(c.Grading),
		announcement.NewHandler(c.Announcements, c.Clock),
		discussion.NewHandler(c.Discussions),
		notification.NewHandler(c.Notifications, c.Hub, c.Clock, c.Auth),
		report.NewHandler(c.Reports),
		backup.NewHandler(c.Backups),
	}
}

func (c *Container) healthz(w http.ResponseWriter, _ *http.Request) error {
	return httpx.OK(w, map[string]string{"status": "ok", "version": config.Version})
}

func (c *Container) readyz(w http.ResponseWriter, r *http.Request) error {
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	if err := c.DB.Ping(ctx); err != nil {
		return fault.Wrap(fault.Unavailable, "system.not_ready", err)
	}
	if err := c.Cache.Ping(ctx); err != nil {
		return fault.Wrap(fault.Unavailable, "system.not_ready", err)
	}
	return httpx.OK(w, map[string]string{"status": "ready", "version": config.Version})
}

func (c *Container) maintenanceGate(r *http.Request, actor *access.Actor) error {
	if actor == nil || actor.IsAdmin() || !c.Settings.Bool(r.Context(), setting.KeyMaintenanceMode) {
		return nil
	}
	if strings.HasPrefix(r.URL.Path, config.APIPrefix+"/auth/") {
		return nil
	}
	return errMaintenance.WithParam("message", c.Settings.String(r.Context(), setting.KeyMaintenanceMessage))
}

func (c *Container) canonicalRedirect(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		canonical := c.Settings.String(r.Context(), setting.KeyCanonicalOrigin)
		if canonical == "" || r.Method != http.MethodGet || isProbe(r.URL.Path) {
			next.ServeHTTP(w, r)
			return
		}
		target, err := url.Parse(canonical)
		if err != nil || strings.EqualFold(target.Host, r.Host) {
			next.ServeHTTP(w, r)
			return
		}
		http.Redirect(w, r, canonical+r.URL.RequestURI(), http.StatusPermanentRedirect)
	})
}

func (c *Container) ServeAPI(ctx context.Context) error {
	listenCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	go c.Settings.Listen(listenCtx)
	go c.Hub.Listen(listenCtx)
	go c.listenRestores(listenCtx)
	server := &http.Server{
		Addr:              config.HTTPAddr,
		Handler:           c.Handler(),
		ReadHeaderTimeout: config.ReadHeaderTimeout,
		ReadTimeout:       config.ReadTimeout,
		WriteTimeout:      writeTimeout,
		IdleTimeout:       config.IdleTimeout,
	}
	errs := make(chan error, 1)
	go func() {
		c.Logger.Info("api listening", "addr", config.HTTPAddr, "version", config.Version)
		errs <- server.ListenAndServe()
	}()
	select {
	case err := <-errs:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
	}
	shutdownCtx, cancelShutdown := context.WithTimeout(context.WithoutCancel(ctx), config.ShutdownTimeout)
	defer cancelShutdown()
	c.Logger.Info("api shutting down")
	return server.Shutdown(shutdownCtx)
}

func (c *Container) listenRestores(ctx context.Context) {
	pubsub := c.Cache.Subscribe(ctx, config.RestoreChannel)
	defer func() { _ = pubsub.Close() }()
	messages := pubsub.Channel()
	for {
		select {
		case <-ctx.Done():
			return
		case _, ok := <-messages:
			if !ok {
				return
			}
			c.DB.Reset()
			c.Logger.InfoContext(ctx, "database pool reset after restore")
		}
	}
}

func isProbe(path string) bool {
	return path == config.APIPrefix+"/healthz" || path == config.APIPrefix+"/readyz"
}
