package upload

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"

	"pjj/internal/modules/setting"
	"pjj/internal/platform/access"
	"pjj/internal/platform/cache"
	"pjj/internal/platform/clock"
	"pjj/internal/platform/config"
	"pjj/internal/platform/database/query"
	"pjj/internal/platform/fault"
	"pjj/internal/platform/storage"
)

type Store interface {
	ActiveBackend(ctx context.Context) (string, error)
	Backends(ctx context.Context) ([]string, error)
	PutIn(ctx context.Context, backend, key string, body io.Reader, size int64, contentType string) error
	GetFrom(ctx context.Context, backend, key string) (io.ReadCloser, error)
	DeleteFrom(ctx context.Context, backend, key string) error
	PresignFrom(ctx context.Context, backend, key, filename, contentType string, inline bool) (string, error)
	WalkIn(ctx context.Context, backend string, fn func(storage.Object) error) error
}

type Settings interface {
	Int(ctx context.Context, key string) int
	Strings(ctx context.Context, key string) []string
}

type Limiter interface {
	Hit(ctx context.Context, key string, limit int64, window time.Duration) (cache.Decision, error)
}

type AccessCheck func(ctx context.Context, actor access.Actor, file File) (bool, error)

type Deps struct {
	Repo     *Repository
	Store    Store
	Settings Settings
	Limiter  Limiter
	Clock    clock.Clock
	Logger   *slog.Logger
}

type Service struct {
	repo     *Repository
	store    Store
	settings Settings
	limiter  Limiter
	clock    clock.Clock
	logger   *slog.Logger

	mu     sync.RWMutex
	checks map[string]AccessCheck
}

func NewService(d Deps) *Service {
	return &Service{
		repo: d.Repo, store: d.Store, settings: d.Settings, limiter: d.Limiter, clock: d.Clock, logger: d.Logger,
		checks: map[string]AccessCheck{},
	}
}

func (s *Service) RegisterAccess(purpose string, check AccessCheck) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.checks[purpose] = check
}

func (s *Service) categoryLimit(ctx context.Context, category string) int64 {
	key := setting.KeyMaxMBDocument
	switch category {
	case categoryImage:
		key = setting.KeyMaxMBImage
	case categoryAudio:
		key = setting.KeyMaxMBAudio
	}
	return int64(s.settings.Int(ctx, key)) << 20
}

func (s *Service) checkRate(ctx context.Context, actor access.Actor) error {
	limit := s.settings.Int(ctx, setting.KeyRateUploadsPerMinute)
	if limit == 0 {
		return nil
	}
	decision, err := s.limiter.Hit(ctx, "upload:user:"+actor.UserID.String(), int64(limit), time.Minute)
	if err != nil {
		return err
	}
	if !decision.Allowed {
		return errTooManyUploads.WithParam("retry_after_seconds", int(decision.RetryAfter.Seconds()))
	}
	return nil
}

func (s *Service) checkPending(ctx context.Context, actor access.Actor) error {
	limit := s.settings.Int(ctx, setting.KeyMaxPendingUploads)
	if limit == 0 {
		return nil
	}
	pending, err := s.repo.CountPending(ctx, actor.UserID, s.clock.Now().Add(-config.OrphanFileTTL))
	if err != nil {
		return err
	}
	if pending >= int64(limit) {
		return errTooManyPending.WithParam("max", limit)
	}
	return nil
}

func (s *Service) Upload(ctx context.Context, actor access.Actor, purpose, fileName string, body io.Reader) (File, error) {
	roles, ok := purposeRoles(purpose)
	if !ok {
		return File{}, errPurpose
	}
	if !actor.HasRole(roles...) {
		return File{}, fault.ErrForbidden
	}
	if err := s.checkRate(ctx, actor); err != nil {
		return File{}, err
	}
	if err := s.checkPending(ctx, actor); err != nil {
		return File{}, err
	}
	name := cleanName(fileName)
	ext := extensionOf(name)
	if macroExtensions[ext] {
		return File{}, errMacro
	}
	kind, known := fileTypes[ext]
	if !known || !slices.Contains(s.settings.Strings(ctx, setting.KeyAllowedTypes), ext) {
		return File{}, errTypeNotAllowed.WithParam("types", strings.Join(s.settings.Strings(ctx, setting.KeyAllowedTypes), ", "))
	}
	limit := s.categoryLimit(ctx, kind.category)
	spooledFile, err := spool(body, limit)
	if err != nil {
		if fault.HasCode(err, errTooLarge.Code) {
			return File{}, errTooLarge.WithParam("max", limit>>20)
		}
		return File{}, err
	}
	defer spooledFile.Close()
	mime, err := detect(spooledFile, ext)
	if err != nil {
		return File{}, err
	}
	if kind.ooxml {
		macro, err := containsMacro(spooledFile)
		if err != nil {
			return File{}, err
		}
		if macro {
			return File{}, errMacro
		}
		if _, err := spooledFile.file.Seek(0, io.SeekStart); err != nil {
			return File{}, err
		}
	}
	var content io.Reader = spooledFile.file
	size := spooledFile.size
	if kind.category == categoryImage {
		encoded, err := reencodeImage(ctx, spooledFile, imageOptions{
			maxPixels: s.settings.Int(ctx, setting.KeyImageMaxPx),
			quality:   s.settings.Int(ctx, setting.KeyImageQuality),
		})
		if err != nil {
			return File{}, err
		}
		content, size, mime, ext = bytes.NewReader(encoded), int64(len(encoded)), "image/webp", "webp"
		name = replaceExtension(name, ext)
	}
	backend, err := s.store.ActiveBackend(ctx)
	if err != nil {
		return File{}, err
	}
	key := storage.NewObjectKey(purpose)
	if err := s.store.PutIn(ctx, backend, key, content, size, mime); err != nil {
		return File{}, err
	}
	created, err := s.repo.Create(ctx, query.CreateFileParams{
		ObjectKey: key, OriginalName: name, Extension: ext, Mime: mime, Size: size, Sha256: spooledFile.sha256,
		OwnerID: actor.UserID, Purpose: purpose, CreatedAt: s.clock.Now(), Backend: backend,
	})
	if err != nil {
		_ = s.store.DeleteFrom(context.WithoutCancel(ctx), backend, key)
		return File{}, err
	}
	return created, nil
}

func (s *Service) Get(ctx context.Context, id uuid.UUID) (File, error) {
	return s.repo.Get(ctx, id)
}

func (s *Service) Claim(ctx context.Context, actor access.Actor, purpose string, ids []uuid.UUID) ([]File, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	unique := make([]uuid.UUID, 0, len(ids))
	for _, id := range ids {
		if !slices.Contains(unique, id) {
			unique = append(unique, id)
		}
	}
	found, err := s.repo.ByIDs(ctx, unique)
	if err != nil {
		return nil, err
	}
	byID := make(map[uuid.UUID]File, len(found))
	for _, file := range found {
		byID[file.ID] = file
	}
	out := make([]File, 0, len(unique))
	claimable := s.clock.Now().Add(-config.OrphanClaimGrace)
	for _, id := range unique {
		file, ok := byID[id]
		if !ok || file.Purpose != purpose || file.PurgingAt != nil {
			return nil, errFileUnavailable
		}
		if file.AttachedAt == nil && (file.OwnerID != actor.UserID || file.CreatedAt.Before(claimable)) {
			return nil, errFileUnavailable
		}
		if file.AttachedAt != nil && file.OwnerID != actor.UserID && actor.Role != access.RoleAdmin {
			allowed, err := s.CanAccess(ctx, actor, file)
			if err != nil {
				return nil, err
			}
			if !allowed {
				return nil, errFileUnavailable
			}
		}
		out = append(out, file)
	}
	marked, err := s.repo.MarkAttached(ctx, unique, s.clock.Now())
	if err != nil {
		return nil, err
	}
	if marked != int64(len(unique)) {
		return nil, errFileUnavailable
	}
	return out, nil
}

func (s *Service) CanAccess(ctx context.Context, actor access.Actor, file File) (bool, error) {
	if file.OwnerID == actor.UserID || actor.Role == access.RoleAdmin {
		return true, nil
	}
	if file.Purpose == PurposeBranding {
		return true, nil
	}
	s.mu.RLock()
	check, ok := s.checks[file.Purpose]
	s.mu.RUnlock()
	if !ok {
		return false, nil
	}
	return check(ctx, actor, file)
}

func (s *Service) DownloadURL(ctx context.Context, actor access.Actor, id uuid.UUID, inline bool) (string, error) {
	file, err := s.repo.Get(ctx, id)
	if err != nil {
		return "", err
	}
	allowed, err := s.CanAccess(ctx, actor, file)
	if err != nil {
		return "", err
	}
	if !allowed {
		return "", fault.ErrNotFound
	}
	inline = inline && (IsImageExtension(file.Extension) || file.Extension == "pdf")
	return s.store.PresignFrom(ctx, file.Backend, file.ObjectKey, file.OriginalName, file.Mime, inline)
}

type purgeBatch func(ctx context.Context, now time.Time) ([]File, error)

func (s *Service) PurgeOrphans(ctx context.Context) (int, error) {
	return s.purge(ctx, func(ctx context.Context, now time.Time) ([]File, error) {
		return s.repo.MarkOrphansPurging(ctx, now, now.Add(-config.OrphanFileTTL), config.OrphanFileBatch)
	})
}

func (s *Service) PurgeDetached(ctx context.Context) (int, error) {
	grace := time.Duration(s.settings.Int(ctx, setting.KeyRetentionDetachedDays)) * 24 * time.Hour
	keys := setting.FileKeys()
	return s.purge(ctx, func(ctx context.Context, now time.Time) ([]File, error) {
		return s.repo.MarkDetachedPurging(ctx, now, now.Add(-grace), keys, config.OrphanFileBatch)
	})
}

func (s *Service) purge(ctx context.Context, next purgeBatch) (int, error) {
	removed, err := s.finishStalePurges(ctx)
	if err != nil {
		return removed, err
	}
	deadline := s.clock.Now().Add(config.FilePurgeBudget)
	for s.clock.Now().Before(deadline) {
		batch, err := next(ctx, s.clock.Now())
		if err != nil {
			return removed, err
		}
		if len(batch) == 0 {
			return removed, nil
		}
		count, err := s.deleteMarked(ctx, batch)
		removed += count
		if err != nil {
			return removed, err
		}
	}
	return removed, nil
}

func (s *Service) finishStalePurges(ctx context.Context) (int, error) {
	stale, err := s.repo.StalePurging(ctx, s.clock.Now().Add(-config.StalePurgingAfter), config.OrphanFileBatch)
	if err != nil {
		return 0, err
	}
	return s.deleteMarked(ctx, stale)
}

func (s *Service) deleteMarked(ctx context.Context, files []File) (int, error) {
	removed := 0
	for _, file := range files {
		if err := s.store.DeleteFrom(ctx, file.Backend, file.ObjectKey); err != nil && !errors.Is(err, storage.ErrBackendUnavailable) {
			return removed, err
		}
		affected, err := s.repo.DeletePurging(ctx, file.ID)
		if err != nil {
			return removed, err
		}
		removed += int(affected)
	}
	return removed, nil
}

func (s *Service) source(ctx context.Context, id uuid.UUID) ([]byte, error) {
	file, err := s.repo.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	body, err := s.store.GetFrom(ctx, file.Backend, file.ObjectKey)
	if err != nil {
		return nil, err
	}
	defer func() { _ = body.Close() }()
	return io.ReadAll(io.LimitReader(body, config.MaxImageRenderBytes))
}

func (s *Service) Render(ctx context.Context, id uuid.UUID, maxPixels int, format string) ([]byte, error) {
	data, err := s.source(ctx, id)
	if err != nil {
		return nil, err
	}
	return renderImage(data, maxPixels, format)
}

func (s *Service) RenderIcon(ctx context.Context, id uuid.UUID, size int) ([]byte, error) {
	data, err := s.source(ctx, id)
	if err != nil {
		return nil, err
	}
	return renderSquare(data, size)
}
