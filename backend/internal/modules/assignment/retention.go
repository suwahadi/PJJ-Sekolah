package assignment

import (
	"context"
	"errors"

	"pjj/internal/modules/audit"
	"pjj/internal/modules/setting"
	"pjj/internal/platform/access"
	"pjj/internal/platform/config"
)

type purgeSummary struct {
	Years       int    `json:"years"`
	EndedBefore string `json:"ended_before"`
	Files       int64  `json:"files"`
}

func (s *Service) PurgeExpiredFiles(ctx context.Context) (int64, error) {
	years := s.settings.Int(ctx, setting.KeyRetentionSubmissionYears)
	if years <= 0 {
		return 0, nil
	}
	now := s.clock.Now()
	cutoff := now.UTC().AddDate(-years, 0, 0)
	deadline := now.Add(config.FilePurgeBudget)
	var removed int64
	var purgeErr error
	for s.clock.Now().Before(deadline) {
		count, err := s.repo.DeleteExpiredFiles(ctx, cutoff, config.SubmissionRetentionBatch)
		removed += count
		if err != nil {
			purgeErr = err
			break
		}
		if count < config.SubmissionRetentionBatch {
			break
		}
	}
	if removed == 0 {
		return 0, purgeErr
	}
	auditErr := s.audit.Record(ctx, audit.Entry{
		Actor: access.System(), Action: auditFilesPurged, Entity: auditEntity,
		After: purgeSummary{Years: years, EndedBefore: cutoff.Format("2006-01-02"), Files: removed},
	})
	return removed, errors.Join(purgeErr, auditErr)
}
