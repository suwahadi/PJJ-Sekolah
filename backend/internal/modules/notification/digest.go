package notification

import (
	"context"
	"fmt"
	"strings"

	"pjj/internal/modules/setting"
	"pjj/internal/platform/config"
	"pjj/internal/platform/i18n"
	"pjj/internal/platform/mailer"
)

const digestLockPrefix = "notify:digest:"

func (s *Service) Digest(ctx context.Context) (int, error) {
	if !s.settings.Bool(ctx, setting.KeyWeeklyDigest) {
		return 0, nil
	}
	now := s.clock.Now()
	local := now.In(s.settings.Location(ctx))
	if local.Weekday() != config.DigestWeekday || local.Hour() != config.DigestHour {
		return 0, nil
	}
	year, week := local.ISOWeek()
	first, err := s.publisher.SetNX(ctx, fmt.Sprintf("%s%d-%02d", digestLockPrefix, year, week), "1", config.DigestLockTTL)
	if err != nil || !first {
		return 0, err
	}
	since := now.Add(-config.DigestWindow)
	recipients, err := s.repo.DigestRecipients(ctx, since)
	if err != nil {
		return 0, err
	}
	appName := s.settings.String(ctx, setting.KeyAppName)
	for _, recipient := range recipients {
		items, err := s.repo.DigestItems(ctx, recipient.ID, since, config.DigestItems)
		if err != nil {
			return 0, err
		}
		lines := make([]string, len(items))
		for i, item := range items {
			lines[i] = "- " + item.Title()
		}
		params := map[string]any{
			"app_name": appName, "name": recipient.FullName, "count": recipient.UnreadCount,
			"items": strings.Join(lines, "\n"), "link": s.origin,
		}
		if err := s.jobs.Enqueue(ctx, mailer.SendArgs{
			To: recipient.Email, Subject: i18n.T("mail.digest_subject", params), Text: i18n.T("mail.digest_body", params),
		}, nil); err != nil {
			return 0, err
		}
	}
	return len(recipients), nil
}
