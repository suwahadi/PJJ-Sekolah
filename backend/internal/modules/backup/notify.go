package backup

import (
	"context"
	"strconv"
	"time"

	"github.com/google/uuid"

	"pjj/internal/modules/notification"
	"pjj/internal/modules/setting"
	"pjj/internal/platform/access"
	"pjj/internal/platform/printout"
)

const day = 24 * time.Hour

func (s *Service) adminIDs(ctx context.Context) ([]uuid.UUID, error) {
	return s.admins.ActiveIDs(ctx, access.RoleAdmin)
}

func (s *Service) FailureTarget(ctx context.Context, id uuid.UUID, _ time.Time) (notification.Delivery, bool, error) {
	b, err := s.repo.Get(ctx, id)
	if err != nil || b.Status != StatusFailed {
		return notification.Delivery{}, false, err
	}
	recipients, err := s.adminIDs(ctx)
	if err != nil {
		return notification.Delivery{}, false, err
	}
	return notification.Delivery{
		Type: notification.TopicBackupFailed, Recipients: recipients, System: true,
		Params: map[string]string{"date": printout.Date(b.CreatedAt.In(s.settings.Location(ctx)))},
	}, true, nil
}

func (s *Service) overdueSince(ctx context.Context, now time.Time) (time.Time, int, error) {
	since, err := s.repo.LastDownload(ctx)
	if err != nil {
		return time.Time{}, 0, err
	}
	if since == nil {
		if since, err = s.repo.FirstSucceededAt(ctx); err != nil || since == nil {
			return time.Time{}, 0, err
		}
	}
	period := time.Duration(s.settings.Int(ctx, setting.KeyBackupReminderDays)) * day
	if period <= 0 {
		return time.Time{}, 0, nil
	}
	return *since, int(now.Sub(*since) / period), nil
}

func (s *Service) Remind(ctx context.Context) error {
	now := s.clock.Now()
	latest, err := s.repo.LatestSucceeded(ctx)
	if err != nil || latest == nil {
		return err
	}
	_, periods, err := s.overdueSince(ctx, now)
	if err != nil || periods < 1 {
		return err
	}
	return s.notifier.Notify(ctx, notification.Event{Topic: notification.TopicBackupReminder, EntityID: latest.ID, At: now})
}

func (s *Service) ReminderTarget(ctx context.Context, id uuid.UUID, now time.Time) (notification.Delivery, bool, error) {
	if _, err := s.repo.Get(ctx, id); err != nil {
		return notification.Delivery{}, false, err
	}
	since, periods, err := s.overdueSince(ctx, now)
	if err != nil || periods < 1 {
		return notification.Delivery{}, false, err
	}
	recipients, err := s.adminIDs(ctx)
	if err != nil {
		return notification.Delivery{}, false, err
	}
	return notification.Delivery{
		Type: notification.TopicBackupReminder, Recipients: recipients, System: true,
		Params: map[string]string{"days": strconv.Itoa(int(now.Sub(since) / day))},
		Key:    notification.TopicBackupReminder + ":" + strconv.FormatInt(since.Unix(), 10) + ":" + strconv.Itoa(periods),
	}, true, nil
}
