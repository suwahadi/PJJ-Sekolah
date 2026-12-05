import { Link } from "react-router";

import { formatDateTime } from "../../../shared/lib/format";
import { t } from "../../../shared/lib/i18n";
import { Button, ButtonLink } from "../../../shared/ui/button";
import { EmptyState, QueryView } from "../../../shared/ui/feedback";
import { PageHeader } from "../../../shared/ui/layout";
import { Badge, Card, type Tone } from "../../../shared/ui/surface";
import { useManagedAnnouncements } from "../api/announcements";
import { audienceLabel } from "../components/announcement-card";

const stateTone: Record<"scheduled" | "active" | "expired", Tone> = {
  scheduled: "warn",
  active: "ok",
  expired: "neutral",
};

export default function ManagedAnnouncementsPage() {
  const feed = useManagedAnnouncements();
  return (
    <div className="flex flex-col gap-6">
      <PageHeader
        crumbs={[{ label: t("nav.announcements"), to: "/announcements" }]}
        title={t("announcement.managed_title")}
        actions={
          <ButtonLink to="/announcements/new" variant="primary" icon="plus">
            {t("announcement.create_title")}
          </ButtonLink>
        }
      />
      <QueryView query={{ ...feed, data: feed.data?.pages }}>
        {(pages) => {
          const items = pages.flatMap((page) => page.data);
          if (items.length === 0) {
            return <EmptyState icon="megaphone" title={t("announcement.empty")} />;
          }
          return (
            <Card className="p-2">
              <ul className="flex flex-col divide-y divide-line">
                {items.map((item) => (
                  <li key={item.id} className="flex flex-wrap items-center gap-3 px-3 py-3">
                    <div className="min-w-0 flex-1">
                      <Link
                        to={`/announcements/${item.id}`}
                        className="font-bold text-brand-text hover:underline"
                      >
                        {item.title}
                      </Link>
                      <p className="text-sm text-muted">
                        {audienceLabel(item)} · {formatDateTime(item.visible_from)}
                      </p>
                    </div>
                    {item.pinned && <Badge tone="warn">{t("announcement.pinned")}</Badge>}
                    <Badge tone={stateTone[item.state]}>{t(`announcement.state_${item.state}`)}</Badge>
                    <ButtonLink to={`/announcements/${item.id}/edit`} size="sm" icon="edit">
                      {t("ui.edit")}
                    </ButtonLink>
                  </li>
                ))}
              </ul>
              {feed.hasNextPage && (
                <div className="flex justify-center p-3">
                  <Button onClick={() => void feed.fetchNextPage()} disabled={feed.isFetchingNextPage}>
                    {t("ui.load_more")}
                  </Button>
                </div>
              )}
            </Card>
          );
        }}
      </QueryView>
    </div>
  );
}
