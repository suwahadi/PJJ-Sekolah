package backup

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/klauspost/compress/zstd"

	"pjj/internal/modules/audit"
	"pjj/internal/modules/notification"
	"pjj/internal/modules/setting"
	"pjj/internal/platform/access"
	"pjj/internal/platform/clock"
	"pjj/internal/platform/config"
	"pjj/internal/platform/crypto"
	"pjj/internal/platform/database"
	"pjj/internal/platform/fault"
	"pjj/internal/platform/jobs"
	"pjj/internal/platform/storage"
)

type Objects interface {
	EachObject(ctx context.Context, fn func(storage.FileRef) error) error
	OpenObject(ctx context.Context, ref storage.FileRef) (io.ReadCloser, error)
	RestoreObject(ctx context.Context, key string, body io.Reader, size int64) (string, error)
	AdoptRestored(ctx context.Context, backend string, keys []string) error
	Reconcile(ctx context.Context, before time.Time, keep map[string]bool) (int, error)
	MigrationStatus(ctx context.Context) (storage.Migration, error)
}

type Keys interface {
	BackupKey() []byte
}

type Settings interface {
	Bool(ctx context.Context, key string) bool
	Int(ctx context.Context, key string) int
	String(ctx context.Context, key string) string
	Location(ctx context.Context) *time.Location
	SetSystem(ctx context.Context, key string, value any) error
	Reload(ctx context.Context) error
}

type Cache interface {
	Flush(ctx context.Context) error
	Publish(ctx context.Context, channel, message string) error
}

type Passwords interface {
	ConfirmPassword(ctx context.Context, actor access.Actor, password string) error
}

type Admins interface {
	ActiveIDs(ctx context.Context, roles ...access.Role) ([]uuid.UUID, error)
}

type Notifier interface {
	Notify(ctx context.Context, event notification.Event) error
}

type Auditor interface {
	Record(ctx context.Context, entry audit.Entry) error
}

type Deps struct {
	Repo         *Repository
	DB           *database.DB
	Database     Database
	Objects      Objects
	Keys         Keys
	Settings     Settings
	Cache        Cache
	Passwords    Passwords
	Admins       Admins
	Notifier     Notifier
	Audit        Auditor
	Jobs         jobs.Enqueuer
	Clock        clock.Clock
	Logger       *slog.Logger
	Dir          string
	Migrate      func(ctx context.Context) error
	Certificates func(ctx context.Context) (*time.Time, error)
}

type Service struct {
	repo         *Repository
	db           *database.DB
	database     Database
	objects      Objects
	keys         Keys
	settings     Settings
	cache        Cache
	passwords    Passwords
	admins       Admins
	notifier     Notifier
	audit        Auditor
	jobs         jobs.Enqueuer
	clock        clock.Clock
	logger       *slog.Logger
	dir          string
	migrate      func(ctx context.Context) error
	certificates func(ctx context.Context) (*time.Time, error)
	freeSpace    func(dir string) (uint64, error)
}

func NewService(d Deps) *Service {
	return &Service{
		repo: d.Repo, db: d.DB, database: d.Database, objects: d.Objects, keys: d.Keys, settings: d.Settings, cache: d.Cache,
		passwords: d.Passwords, admins: d.Admins, notifier: d.Notifier, audit: d.Audit, jobs: d.Jobs, clock: d.Clock,
		logger: d.Logger, dir: d.Dir, migrate: d.Migrate, certificates: d.Certificates, freeSpace: diskFree,
	}
}

func (s *Service) directoryReady() bool {
	if s.dir == "" {
		return false
	}
	info, err := os.Stat(s.dir)
	return err == nil && info.IsDir()
}

func (s *Service) path(b Backup) (string, error) {
	if !b.Ready() {
		return "", errNotReady
	}
	full := filepath.Join(s.dir, *b.FileName)
	if _, err := os.Stat(full); err != nil {
		return "", errFileMissing
	}
	return full, nil
}

func (s *Service) List(ctx context.Context, page database.Page) ([]Backup, error) {
	return s.repo.List(ctx, page)
}

func (s *Service) Get(ctx context.Context, id uuid.UUID) (Backup, error) {
	return s.repo.Get(ctx, id)
}

func (s *Service) enqueue(ctx context.Context, kind string, scheduledFor *time.Time, requestedBy *uuid.UUID, after func(context.Context, Backup) error) (Backup, error) {
	var created Backup
	err := s.db.InTx(ctx, func(ctx context.Context) error {
		var err error
		created, err = s.repo.Insert(ctx, kind, s.settings.Bool(ctx, setting.KeyBackupIncludeFiles), scheduledFor, requestedBy, s.clock.Now())
		if err != nil {
			return err
		}
		if err := s.jobs.Enqueue(ctx, RunArgs{BackupID: created.ID}, nil); err != nil {
			return err
		}
		if after == nil {
			return nil
		}
		return after(ctx, created)
	})
	return created, err
}

func (s *Service) Create(ctx context.Context, actor access.Actor) (Backup, error) {
	if !s.directoryReady() {
		return Backup{}, errNoDirectory
	}
	busy, err := s.repo.Busy(ctx)
	if err != nil {
		return Backup{}, err
	}
	if busy {
		return Backup{}, errBusy
	}
	return s.enqueue(ctx, KindManual, nil, &actor.UserID, func(ctx context.Context, b Backup) error {
		return s.audit.Record(ctx, audit.Entry{Actor: actor, Action: auditActionCreate, Entity: auditEntity, EntityID: b.ID.String()})
	})
}

func lastSlot(now time.Time, frequency, weekday, at string) (time.Time, bool) {
	clockTime, err := time.Parse("15:04", at)
	if err != nil {
		return time.Time{}, false
	}
	slot := time.Date(now.Year(), now.Month(), now.Day(), clockTime.Hour(), clockTime.Minute(), 0, 0, now.Location())
	if slot.After(now) {
		slot = slot.AddDate(0, 0, -1)
	}
	if frequency != setting.FrequencyWeekly {
		return slot, true
	}
	target := slices.Index(setting.Weekdays, weekday)
	if target < 0 {
		return time.Time{}, false
	}
	for range 7 {
		if (int(slot.Weekday())+6)%7 == target {
			return slot, true
		}
		slot = slot.AddDate(0, 0, -1)
	}
	return time.Time{}, false
}

func (s *Service) Schedule(ctx context.Context) error {
	if !s.settings.Bool(ctx, setting.KeyBackupEnabled) || !s.directoryReady() {
		return nil
	}
	now := s.clock.Now()
	slot, ok := lastSlot(now.In(s.settings.Location(ctx)), s.settings.String(ctx, setting.KeyBackupFrequency),
		s.settings.String(ctx, setting.KeyBackupWeekday), s.settings.String(ctx, setting.KeyBackupTime))
	if !ok || now.Sub(slot) > config.BackupScheduleWindow {
		return nil
	}
	busy, err := s.repo.Busy(ctx)
	if err != nil || busy {
		return err
	}
	at := slot.UTC()
	_, err = s.enqueue(ctx, KindScheduled, &at, nil, nil)
	if errors.Is(err, fault.ErrNotFound) {
		return nil
	}
	return err
}

func (s *Service) fileName(b Backup, now time.Time, loc *time.Location) string {
	return config.BackupFilePrefix + now.In(loc).Format(config.BackupTimeLayout) + "-" + strings.SplitN(b.ID.String(), "-", 2)[0] + config.BackupFileExtension
}

func (s *Service) Run(ctx context.Context, id uuid.UUID) error {
	b, err := s.repo.Start(ctx, id, s.clock.Now())
	if errors.Is(err, fault.ErrNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	result, err := s.write(ctx, b)
	now := s.clock.Now()
	if err != nil {
		code := failureCode(err, failWrite)
		s.logger.ErrorContext(ctx, "backup failed", "backup_id", b.ID, "code", code, "error", err)
		if ferr := s.repo.Fail(ctx, b.ID, code, now); ferr != nil {
			return ferr
		}
		return s.notifier.Notify(ctx, notification.Event{Topic: notification.TopicBackupFailed, EntityID: b.ID, At: now})
	}
	if _, err := s.repo.Finish(ctx, b.ID, result, now); err != nil {
		return err
	}
	return s.prune(ctx)
}

func (s *Service) write(ctx context.Context, b Backup) (finished, error) {
	if !s.directoryReady() {
		return finished{}, errNoDirectory
	}
	schema, err := s.db.SchemaVersion(ctx)
	if err != nil {
		return finished{}, err
	}
	name := s.fileName(b, s.clock.Now(), s.settings.Location(ctx))
	if err := s.ensureSpace(ctx, b.IncludeFiles); err != nil {
		return finished{}, err
	}
	partial := s.partialPath(b.ID)
	file, err := os.OpenFile(partial, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
	if err != nil {
		return finished{}, failAt(failWrite, err)
	}
	keep := false
	defer func() {
		_ = file.Close()
		if !keep {
			_ = os.Remove(partial)
		}
	}()
	digest := sha256.New()
	counter := &countingWriter{w: io.MultiWriter(file, digest)}
	objects, err := s.pack(ctx, counter, b, schema)
	if err != nil {
		return finished{}, err
	}
	if err := file.Sync(); err != nil {
		return finished{}, failAt(failWrite, err)
	}
	if err := file.Close(); err != nil {
		return finished{}, failAt(failWrite, err)
	}
	if err := os.Rename(partial, filepath.Join(s.dir, name)); err != nil {
		return finished{}, failAt(failWrite, err)
	}
	keep = true
	return finished{
		FileName: name, Size: counter.n, Checksum: hex.EncodeToString(digest.Sum(nil)), Objects: int32(objects),
		SchemaVersion: schema, AppVersion: config.Version,
	}, nil
}

func (s *Service) pack(ctx context.Context, w io.Writer, b Backup, schema int64) (int, error) {
	sealed, err := crypto.NewSealWriter(w, s.keys.BackupKey())
	if err != nil {
		return 0, failAt(failWrite, err)
	}
	compressed, err := zstd.NewWriter(sealed)
	if err != nil {
		return 0, failAt(failWrite, err)
	}
	archive, err := newArchiveWriter(compressed)
	if err != nil {
		return 0, failAt(failWrite, err)
	}
	var entries []ObjectEntry
	if b.IncludeFiles {
		if entries, err = s.storeObjects(ctx); err != nil {
			return 0, failAt(failObjects, err)
		}
	}
	list, err := json.Marshal(entries)
	if err != nil {
		return 0, failAt(failWrite, err)
	}
	if err := archive.Add(objectsEntry, bytes.NewReader(list)); err != nil {
		return 0, failAt(failWrite, err)
	}
	if err := s.addDatabase(ctx, archive); err != nil {
		return 0, err
	}
	manifest := Manifest{
		Format: formatObjects, AppVersion: config.Version, SchemaVersion: schema, CreatedAt: s.clock.Now().UTC(),
		IncludeFiles: b.IncludeFiles, Objects: len(entries),
	}
	if err := archive.Finish(manifest); err != nil {
		return 0, failAt(failWrite, err)
	}
	if err := compressed.Close(); err != nil {
		return 0, failAt(failWrite, err)
	}
	if err := sealed.Close(); err != nil {
		return 0, failAt(failWrite, err)
	}
	return len(entries), nil
}

func (s *Service) addDatabase(ctx context.Context, archive *archiveWriter) error {
	reader, writer := io.Pipe()
	done := make(chan error, 1)
	go func() {
		err := s.database.Dump(ctx, writer)
		_ = writer.CloseWithError(err)
		done <- err
	}()
	addErr := archive.Add(databaseEntry, reader)
	_ = reader.CloseWithError(addErr)
	dumpErr := <-done
	if dumpErr != nil {
		return failAt(failDump, dumpErr)
	}
	return failAt(failWrite, addErr)
}

func (s *Service) prune(ctx context.Context) error {
	return s.pruneKeeping(ctx, s.settings.Int(ctx, setting.KeyBackupRetentionCount))
}

func (s *Service) pruneKeeping(ctx context.Context, keep int) error {
	if _, err := s.repo.DeleteFailedBefore(ctx, s.clock.Now().Add(-config.FailedBackupRetention)); err != nil {
		return err
	}
	expired, err := s.repo.Expired(ctx, keep)
	if err != nil {
		return err
	}
	for _, b := range expired {
		if b.Ready() {
			if err := os.Remove(filepath.Join(s.dir, *b.FileName)); err != nil && !errors.Is(err, os.ErrNotExist) {
				return err
			}
		}
		if err := s.repo.Delete(ctx, b.ID); err != nil {
			return err
		}
	}
	return s.sweepObjects(ctx)
}

type Export struct {
	Backup      Backup
	File        *os.File
	Incremental bool
	path        string
}

func (e *Export) Close() {
	_ = e.File.Close()
}

func (s *Service) Open(ctx context.Context, actor access.Actor, id uuid.UUID) (*Export, error) {
	b, err := s.repo.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	full, err := s.path(b)
	if err != nil {
		return nil, err
	}
	_, incremental, err := s.objectList(full)
	if err != nil {
		return nil, failAt(errCorrupt.Code, err)
	}
	file, err := os.Open(full)
	if err != nil {
		return nil, errFileMissing
	}
	err = s.db.InTx(ctx, func(ctx context.Context) error {
		if err := s.repo.MarkDownloaded(ctx, b.ID, s.clock.Now()); err != nil {
			return err
		}
		return s.audit.Record(ctx, audit.Entry{Actor: actor, Action: auditActionDownload, Entity: auditEntity, EntityID: b.ID.String()})
	})
	if err != nil {
		_ = file.Close()
		return nil, err
	}
	return &Export{Backup: b, File: file, Incremental: incremental, path: full}, nil
}

func (s *Service) WriteFull(ctx context.Context, export *Export, w io.Writer) error {
	err := s.writeFull(ctx, export.path, w)
	if err != nil {
		s.logger.ErrorContext(ctx, "backup export failed", "backup_id", export.Backup.ID, "error", err)
	}
	return err
}

func (s *Service) writeFull(ctx context.Context, path string, w io.Writer) error {
	opened, err := s.openArchive(path)
	if err != nil {
		return err
	}
	defer opened.Close()
	entries, _, err := readObjectList(opened.archive)
	if err != nil {
		return err
	}
	sealed, err := crypto.NewSealWriter(w, s.keys.BackupKey())
	if err != nil {
		return err
	}
	compressed, err := zstd.NewWriter(sealed)
	if err != nil {
		return err
	}
	defer func() { _ = compressed.Close() }()
	archive, err := newArchiveWriter(compressed)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if err := s.copyStored(archive, entry); err != nil {
			return err
		}
	}
	var manifest *Manifest
	for {
		name, body, err := opened.archive.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return err
		}
		if name == manifestEntry {
			if manifest, err = parseManifest(body); err != nil {
				return err
			}
			continue
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := archive.Add(name, body); err != nil {
			return err
		}
	}
	if manifest == nil {
		return errArchiveCorrupt
	}
	manifest.Format = archiveFormat
	if err := archive.Finish(*manifest); err != nil {
		return err
	}
	if err := compressed.Close(); err != nil {
		return err
	}
	return sealed.Close()
}

func (s *Service) copyStored(archive *archiveWriter, entry ObjectEntry) error {
	stored, err := s.openStored(entry)
	if err != nil {
		return err
	}
	defer func() { _ = stored.Close() }()
	if err := archive.Add(objectPrefix+entry.Key, stored); err != nil {
		return err
	}
	return stored.Verify()
}

type countingWriter struct {
	w io.Writer
	n int64
}

func (c *countingWriter) Write(p []byte) (int, error) {
	n, err := c.w.Write(p)
	c.n += int64(n)
	return n, err
}
