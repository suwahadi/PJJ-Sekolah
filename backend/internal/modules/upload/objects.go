package upload

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"

	"pjj/internal/platform/config"
	"pjj/internal/platform/fault"
	"pjj/internal/platform/storage"
)

const restoredContentType = "application/octet-stream"

var errCopyMismatch = errors.New("upload: copied object does not match its source")

func (s *Service) MigrationStatus(ctx context.Context) (storage.Migration, error) {
	backend, err := s.store.ActiveBackend(ctx)
	if err != nil {
		return storage.Migration{}, err
	}
	pending, err := s.repo.CountOutsideBackend(ctx, backend)
	if err != nil {
		return storage.Migration{}, err
	}
	return storage.Migration{Backend: backend, Pending: pending}, nil
}

func (s *Service) MigrateObjects(ctx context.Context) (int, bool, error) {
	deadline := s.clock.Now().Add(config.ObjectMigrationBudget)
	after := uuid.Nil
	moved := 0
	for s.clock.Now().Before(deadline) {
		target, err := s.store.ActiveBackend(ctx)
		if err != nil {
			return moved, false, err
		}
		batch, err := s.repo.OutsideBackend(ctx, target, after, config.ObjectMigrationBatch)
		if err != nil {
			return moved, false, err
		}
		if len(batch) == 0 {
			return moved, false, nil
		}
		for _, file := range batch {
			after = file.ID
			done, err := s.migrateFile(ctx, file, target)
			if err != nil {
				return moved, false, err
			}
			if done {
				moved++
			}
		}
	}
	return moved, true, nil
}

func (s *Service) migrateFile(ctx context.Context, file File, target string) (bool, error) {
	err := s.copyObject(ctx, file, target)
	switch {
	case errors.Is(err, storage.ErrObjectMissing):
		if !s.objectExists(ctx, target, file.ObjectKey) {
			s.logger.WarnContext(ctx, "object missing during migration", "file_id", file.ID, "backend", file.Backend)
			return false, nil
		}
	case errors.Is(err, errCopyMismatch):
		s.logger.WarnContext(ctx, "object copy mismatch during migration", "file_id", file.ID, "backend", target)
		_ = s.store.DeleteFrom(ctx, target, file.ObjectKey)
		return false, nil
	case err != nil:
		return false, err
	}
	affected, err := s.repo.MoveBackend(ctx, file.ID, file.Backend, target)
	if err != nil {
		return false, err
	}
	if affected == 0 {
		return false, s.discardCopy(ctx, file, target)
	}
	if err := s.store.DeleteFrom(ctx, file.Backend, file.ObjectKey); err != nil && !errors.Is(err, storage.ErrBackendUnavailable) {
		return true, err
	}
	return true, nil
}

func (s *Service) copyObject(ctx context.Context, file File, target string) error {
	body, err := s.store.GetFrom(ctx, file.Backend, file.ObjectKey)
	if err != nil {
		return err
	}
	defer func() { _ = body.Close() }()
	digest := sha256.New()
	if err := s.store.PutIn(ctx, target, file.ObjectKey, io.TeeReader(body, digest), file.Size, file.Mime); err != nil {
		return err
	}
	copied, err := s.objectSum(ctx, target, file.ObjectKey)
	if err != nil {
		return err
	}
	if copied != hex.EncodeToString(digest.Sum(nil)) {
		return errCopyMismatch
	}
	return nil
}

func (s *Service) objectSum(ctx context.Context, backend, key string) (string, error) {
	body, err := s.store.GetFrom(ctx, backend, key)
	if err != nil {
		return "", err
	}
	defer func() { _ = body.Close() }()
	digest := sha256.New()
	if _, err := io.Copy(digest, body); err != nil {
		return "", err
	}
	return hex.EncodeToString(digest.Sum(nil)), nil
}

func (s *Service) objectExists(ctx context.Context, backend, key string) bool {
	_, err := s.objectSum(ctx, backend, key)
	return err == nil
}

func (s *Service) discardCopy(ctx context.Context, file File, target string) error {
	current, err := s.repo.Get(ctx, file.ID)
	if err != nil && !errors.Is(err, fault.ErrNotFound) {
		return err
	}
	if err == nil && current.Backend == target {
		return nil
	}
	return s.store.DeleteFrom(ctx, target, file.ObjectKey)
}

func (s *Service) EachObject(ctx context.Context, fn func(storage.FileRef) error) error {
	after := uuid.Nil
	for {
		batch, err := s.repo.Live(ctx, after, config.OrphanFileBatch)
		if err != nil {
			return err
		}
		if len(batch) == 0 {
			return nil
		}
		for _, file := range batch {
			after = file.ID
			if err := fn(storage.FileRef{Key: file.ObjectKey, Backend: file.Backend, Size: file.Size}); err != nil {
				return err
			}
		}
	}
}

func (s *Service) OpenObject(ctx context.Context, ref storage.FileRef) (io.ReadCloser, error) {
	return s.store.GetFrom(ctx, ref.Backend, ref.Key)
}

func (s *Service) RestoreObject(ctx context.Context, key string, body io.Reader, size int64) (string, error) {
	backend, err := s.store.ActiveBackend(ctx)
	if err != nil {
		return "", err
	}
	return backend, s.store.PutIn(ctx, backend, key, body, size, restoredContentType)
}

func (s *Service) AdoptRestored(ctx context.Context, backend string, keys []string) error {
	for chunk := range slices.Chunk(keys, config.ObjectReconcileBatch) {
		if _, err := s.repo.AdoptBackend(ctx, backend, chunk); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) ReconcileBucket(ctx context.Context) (int, error) {
	return s.Reconcile(ctx, s.clock.Now().Add(-config.ObjectReconcileGrace), nil)
}

func (s *Service) Reconcile(ctx context.Context, before time.Time, keep map[string]bool) (int, error) {
	backends, err := s.store.Backends(ctx)
	if err != nil {
		return 0, err
	}
	removed := 0
	for _, backend := range backends {
		count, err := s.reconcileBackend(ctx, backend, before, keep)
		removed += count
		if err != nil {
			return removed, err
		}
	}
	return removed, nil
}

func (s *Service) reconcileBackend(ctx context.Context, backend string, before time.Time, keep map[string]bool) (int, error) {
	removed := 0
	pending := make([]string, 0, config.ObjectReconcileBatch)
	flush := func() error {
		if len(pending) == 0 {
			return nil
		}
		rows, err := s.repo.KeysInBackend(ctx, backend, pending)
		if err != nil {
			return err
		}
		known := make(map[string]bool, len(rows))
		for _, key := range rows {
			known[key] = true
		}
		for _, key := range pending {
			if known[key] {
				continue
			}
			if err := s.store.DeleteFrom(ctx, backend, key); err != nil {
				return err
			}
			removed++
		}
		pending = pending[:0]
		return nil
	}
	err := s.store.WalkIn(ctx, backend, func(object storage.Object) error {
		if keep[object.Key] || !object.LastModified.Before(before) || !ownedKey(object.Key) {
			return nil
		}
		pending = append(pending, object.Key)
		if len(pending) < config.ObjectReconcileBatch {
			return nil
		}
		return flush()
	})
	if err != nil {
		return removed, err
	}
	return removed, flush()
}

func ownedKey(key string) bool {
	purpose, id, ok := strings.Cut(key, "/")
	if !ok {
		return false
	}
	if _, known := purposeRoles(purpose); !known {
		return false
	}
	_, err := uuid.Parse(id)
	return err == nil
}
