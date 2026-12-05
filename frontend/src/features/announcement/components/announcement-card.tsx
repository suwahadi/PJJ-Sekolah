import { Link } from "react-router";

import type { Announcement } from "../../../shared/api/types";
import { formatDateTime } from "../../../shared/lib/format";
import { t } from "../../../shared/lib/i18n";
import { Icon } from "../../../shared/ui/icon";
import { Badge, Card } from "../../../shared/ui/surface";

export function audienceLabel(announcement: Announcement): string {
  if (announcement.targets.length > 0) {
    return announcement.targets
      .map((target) =>
        target.subject_name ? `${target.subject_name} · ${target.class_name}` : target.class_name,
      )
      .join(", ");
  }
  return t(`announcement.audience_${announcement.audience}`);
}

export function AnnouncementCard({
  announcement,
  compact,
}: {
  announcement: Announcement;
  compact?: boolean;
}) {
  return (
    <Link to={`/announcements/${announcement.id}`} className="group block rounded-2xl">
      <Card className="flex flex-col gap-2 p-4 transition-colors group-hover:border-line-strong md:p-5">
        <div className="flex flex-wrap items-center gap-2">
          {announcement.pinned && (
            <Badge tone="warn">
              <Icon name="flag" className="size-3.5" />
              {t("announcement.pinned")}
            </Badge>
          )}
          {announcement.state !== "active" && (
            <Badge tone="neutral">{t(`announcement.state_${announcement.state}`)}</Badge>
          )}
          <span className="text-sm text-muted">{audienceLabel(announcement)}</span>
        </div>
        <p className="text-[17px] leading-snug font-bold text-brand-text">{announcement.title}</p>
        {!compact && <p className="line-clamp-2 text-[15px] text-soft">{announcement.body}</p>}
        <p className="text-sm text-muted">
          {announcement.author.full_name} · {formatDateTime(announcement.visible_from)}
        </p>
      </Card>
    </Link>
  );
}
