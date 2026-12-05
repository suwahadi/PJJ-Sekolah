package app

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"time"

	"pjj/internal/platform/config"
	"pjj/internal/platform/database"
)

var errUsage = errors.New("usage: pjj <api|worker|migrate [up|down|status]|admin create --username <name> --name <full name>|backup restore <file>>")

func Run(ctx context.Context, args []string, stdout io.Writer) error {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	slog.SetDefault(logger)
	if len(args) == 0 {
		return errUsage
	}
	switch args[0] {
	case "api":
		return runWithContainer(ctx, logger, config.APIStatementTimeout, func(c *Container) error { return c.ServeAPI(ctx) })
	case "worker":
		return runWithContainer(ctx, logger, config.WorkerStatementTimeout, func(c *Container) error { return c.RunWorker(ctx) })
	case "migrate":
		return runMigrate(ctx, logger, args[1:])
	case "admin":
		return runAdmin(ctx, logger, args[1:], stdout)
	case "backup":
		return runBackup(ctx, logger, args[1:], stdout)
	default:
		return errUsage
	}
}

func runWithContainer(ctx context.Context, logger *slog.Logger, statementTimeout time.Duration, fn func(*Container) error) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	container, err := NewContainer(ctx, cfg, logger, statementTimeout)
	if err != nil {
		return err
	}
	defer container.Close()
	return fn(container)
}

func runMigrate(ctx context.Context, logger *slog.Logger, args []string) error {
	cfg, err := config.LoadDatabaseOnly()
	if err != nil {
		return err
	}
	db, err := database.Open(ctx, cfg.DatabaseURL, config.NoStatementTimeout)
	if err != nil {
		return err
	}
	defer db.Close()
	direction := "up"
	if len(args) > 0 {
		direction = args[0]
	}
	switch direction {
	case "up":
		return db.MigrateUp(ctx, logger)
	case "down":
		return db.MigrateDown(ctx, logger)
	case "status":
		return db.MigrationStatus(ctx, logger)
	default:
		return errUsage
	}
}

func runAdmin(ctx context.Context, logger *slog.Logger, args []string, stdout io.Writer) error {
	if len(args) == 0 || args[0] != "create" {
		return errUsage
	}
	flags := flag.NewFlagSet("admin create", flag.ContinueOnError)
	username := flags.String("username", "", "admin username")
	fullName := flags.String("name", "", "admin full name")
	if err := flags.Parse(args[1:]); err != nil {
		return err
	}
	return runWithContainer(ctx, logger, config.NoStatementTimeout, func(c *Container) error {
		created, password, err := c.Users.CreateAdmin(ctx, *username, *fullName)
		if err != nil {
			return err
		}
		_, err = fmt.Fprintf(stdout, "username=%s\npassword=%s\n", *created.Username, password)
		return err
	})
}

func runBackup(ctx context.Context, logger *slog.Logger, args []string, stdout io.Writer) error {
	if len(args) != 2 || args[0] != "restore" {
		return errUsage
	}
	return runWithContainer(ctx, logger, config.NoStatementTimeout, func(c *Container) error {
		if err := c.Backups.RestoreFile(ctx, args[1], ""); err != nil {
			return err
		}
		_, err := fmt.Fprintln(stdout, "restore finished")
		return err
	})
}
