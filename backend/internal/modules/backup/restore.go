package backup

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/klauspost/compress/zstd"

	"pjj/internal/modules/audit"
	"pjj/internal/modules/setting"
	"pjj/internal/platform/access"
	"pjj/internal/platform/config"
	"pjj/internal/platform/crypto"
	"pjj/internal/platform/database"
	"pjj/internal/platform/fault"
)

const objectContentType = "application/octet-stream"

func (s *Service) RequestRestore(ctx context.Context, actor access.Actor, id uuid.UUID, password string) (Backup, error) {
	if err := s.passwords.ConfirmPassword(ctx, actor, password); err != nil {
		return Backup{}, err
	}
	b, err := s.repo.Get(ctx, id)
	if err != nil {
		return Backup{}, err
	}
	if _, err := s.path(b); err != nil {
		return Backup{}, err
	}
	busy, err := s.repo.Busy(ctx)
	if err != nil {
		return Backup{}, err
	}
	if busy {
		return Backup{}, errBusy
	}
	running, err := s.repo.RunningAttempts(ctx)
	if err != nil {
		return Backup{}, err
	}
	if running > 0 {
		return Backup{}, errAttemptsRunning.WithParam("count", running)
	}
	maintenance := s.settings.Bool(ctx, setting.KeyMaintenanceMode)
	err = s.db.InTx(ctx, func(ctx context.Context) error {
		if b, err = s.repo.RequestRestore(ctx, id, actor.UserID, s.clock.Now()); err != nil {
			return err
		}
		if err := s.jobs.Enqueue(ctx, RestoreArgs{BackupID: id, RequestedBy: actor.UserID, Maintenance: maintenance}, nil); err != nil {
			return err
		}
		return s.audit.Record(ctx, audit.Entry{Actor: actor, Action: auditActionRestore, Entity: auditEntity, EntityID: id.String()})
	})
	if err != nil {
		return Backup{}, err
	}
	return b, s.settings.SetSystem(ctx, setting.KeyMaintenanceMode, true)
}

func (s *Service) RunRestore(ctx context.Context, req RestoreRequest) error {
	b, err := s.repo.Get(ctx, req.BackupID)
	if err != nil || b.RestoreStatus == nil || *b.RestoreStatus != StatusPending {
		if errors.Is(err, fault.ErrNotFound) {
			return nil
		}
		return err
	}
	if err := s.repo.SetRestore(ctx, b.ID, StatusRunning, nil, nil); err != nil {
		return err
	}
	full, err := s.path(b)
	if err == nil {
		err = s.RestoreFile(ctx, full, deref(b.Checksum))
	}
	now := s.clock.Now()
	if err != nil {
		code := failureCode(err, failRestore)
		s.logger.ErrorContext(ctx, "restore failed", "backup_id", b.ID, "code", code, "error", err)
		if serr := s.repo.SetRestore(ctx, b.ID, StatusFailed, &code, &now); serr != nil {
			return serr
		}
		if !req.Maintenance {
			return s.settings.SetSystem(ctx, setting.KeyMaintenanceMode, false)
		}
		return nil
	}
	if err := s.repo.SetRestore(ctx, b.ID, StatusSucceeded, nil, &now); err != nil {
		return err
	}
	return s.audit.Record(ctx, audit.Entry{
		Actor: access.Actor{UserID: req.RequestedBy, Role: access.RoleAdmin}, Action: auditActionRestored, Entity: auditEntity,
		EntityID: b.ID.String(),
	})
}

func deref(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

type openedArchive struct {
	file    *os.File
	decoder *zstd.Decoder
	archive *archiveReader
}

func (o *openedArchive) Close() {
	o.decoder.Close()
	_ = o.file.Close()
}

func (s *Service) openArchive(path string) (*openedArchive, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, errFileMissing
	}
	plain, err := crypto.NewOpenReader(bufio.NewReaderSize(file, config.BackupChunkBytes), s.keys.BackupKey())
	if err != nil {
		_ = file.Close()
		return nil, failAt(errCorrupt.Code, err)
	}
	decoder, err := zstd.NewReader(plain)
	if err != nil {
		_ = file.Close()
		return nil, failAt(errCorrupt.Code, err)
	}
	opened := &openedArchive{file: file, decoder: decoder}
	if opened.archive, err = newArchiveReader(decoder); err != nil {
		opened.Close()
		return nil, failAt(errCorrupt.Code, err)
	}
	return opened, nil
}

func (s *Service) Inspect(path, checksum string) (Manifest, error) {
	file, err := os.Open(path)
	if err != nil {
		return Manifest{}, errFileMissing
	}
	defer func() { _ = file.Close() }()
	digest := sha256.New()
	plain, err := crypto.NewOpenReader(io.TeeReader(bufio.NewReaderSize(file, config.BackupChunkBytes), digest), s.keys.BackupKey())
	if err != nil {
		return Manifest{}, errCorrupt
	}
	decoder, err := zstd.NewReader(plain)
	if err != nil {
		return Manifest{}, errCorrupt
	}
	defer decoder.Close()
	manifest, err := verifyArchive(decoder)
	if err != nil {
		return Manifest{}, errCorrupt
	}
	if _, err := io.Copy(io.Discard, decoder); err != nil {
		return Manifest{}, errCorrupt
	}
	if checksum != "" && !strings.EqualFold(hex.EncodeToString(digest.Sum(nil)), checksum) {
		return Manifest{}, errChecksum
	}
	return manifest, nil
}

func (s *Service) RestoreFile(ctx context.Context, path, checksum string) error {
	manifest, err := s.Inspect(path, checksum)
	if err != nil {
		return err
	}
	latest, err := database.LatestMigration()
	if err != nil {
		return err
	}
	if manifest.SchemaVersion > latest {
		return errSchemaNewer
	}
	snapshot, err := s.repo.All(ctx)
	if err != nil {
		return err
	}
	if err := s.apply(ctx, path, manifest); err != nil {
		return err
	}
	s.db.Reset()
	if err := s.migrate(ctx); err != nil {
		return failAt(failRestore, err)
	}
	if err := s.repo.Replace(ctx, snapshot); err != nil {
		return failAt(failRestore, err)
	}
	if err := s.cache.Flush(ctx); err != nil {
		return failAt(failRestore, err)
	}
	if err := s.cache.Publish(ctx, config.RestoreChannel, s.clock.Now().UTC().Format(time.RFC3339Nano)); err != nil {
		return failAt(failRestore, err)
	}
	return s.settings.Reload(ctx)
}

func (s *Service) apply(ctx context.Context, path string, manifest Manifest) error {
	opened, err := s.openArchive(path)
	if err != nil {
		return err
	}
	defer opened.Close()
	for {
		name, entry, err := opened.archive.Next()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return failAt(errCorrupt.Code, err)
		}
		switch {
		case strings.HasPrefix(name, objectPrefix) && len(name) > len(objectPrefix):
			if err := s.objects.Put(ctx, strings.TrimPrefix(name, objectPrefix), entry, manifest.size(name), objectContentType); err != nil {
				return failAt(failObjects, err)
			}
		case name == databaseEntry:
			if err := s.database.Restore(ctx, entry); err != nil {
				return failAt(failRestore, err)
			}
		}
	}
}
