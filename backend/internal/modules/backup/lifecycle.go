package backup

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/google/uuid"

	"pjj/internal/modules/setting"
	"pjj/internal/platform/config"
)

func diskFree(dir string) (uint64, error) {
	var stat syscall.Statfs_t
	if err := syscall.Statfs(dir, &stat); err != nil {
		return 0, err
	}
	return stat.Bavail * uint64(stat.Bsize), nil
}

func (s *Service) partialPath(id uuid.UUID) string {
	return filepath.Join(s.dir, "."+id.String()+partialSuffix)
}

func (s *Service) ensureSpace(ctx context.Context) error {
	last, err := s.repo.LatestSucceeded(ctx)
	if err != nil || last == nil || last.SizeBytes == nil {
		return err
	}
	need := uint64(float64(*last.SizeBytes) * config.BackupSpaceFactor)
	if enough, err := s.hasSpace(need); err != nil || enough {
		return err
	}
	keep := max(1, s.settings.Int(ctx, setting.KeyBackupRetentionCount)-1)
	if err := s.pruneKeeping(ctx, keep); err != nil {
		return err
	}
	enough, err := s.hasSpace(need)
	if err != nil {
		return err
	}
	if !enough {
		return errDiskFull
	}
	return nil
}

func (s *Service) hasSpace(need uint64) (bool, error) {
	free, err := s.freeSpace(s.dir)
	if err != nil {
		return false, failAt(failWrite, err)
	}
	return free >= need, nil
}

func (s *Service) Recover(ctx context.Context) (int64, error) {
	now := s.clock.Now()
	failed, err := s.repo.FailStale(ctx, failStale, now.Add(-config.BackupJobTimeout), now)
	if err != nil {
		return 0, err
	}
	return failed, s.removeAbandonedPartials(ctx)
}

func (s *Service) removeAbandonedPartials(ctx context.Context) error {
	if !s.directoryReady() {
		return nil
	}
	entries, err := os.ReadDir(s.dir)
	if err != nil {
		return err
	}
	running, err := s.repo.RunningIDs(ctx)
	if err != nil {
		return err
	}
	active := make(map[string]bool, len(running))
	for _, id := range running {
		active[filepath.Base(s.partialPath(id))] = true
	}
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || active[name] || !strings.HasPrefix(name, ".") || !strings.HasSuffix(name, partialSuffix) {
			continue
		}
		if err := os.Remove(filepath.Join(s.dir, name)); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	return nil
}
