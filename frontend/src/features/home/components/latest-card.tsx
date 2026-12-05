import { Link } from "react-router";

import { t } from "../../../shared/lib/i18n";
import { ListSkeleton, QueryView } from "../../../shared/ui/feedback";
import { Card, CardTitle } from "../../../shared/ui/surface";
import { useAnnouncementFeed } from "../../announcement/api/announcements";
import { AnnouncementCard } from "../../announcement/components/announcement-card";
import { useNotificationFeed } from "../../notification/api/notifications";
import { NotificationList } from "../../notification/components/notification-list";

const HOME_LIMIT = 5;
const ANNOUNCEMENT_LIMIT = 3;

function MoreLink({ to, label }: { to: string; label: string }) {
  return (
    <Link
      to={to}
      className="inline-flex min-h-11 items-center text-[15px] font-bold text-brand-text underline-offset-4 hover:underline"
    >
      {label}
    </Link>
  );
}

export function LatestNotificationsCard() {
  const feed = useNotificationFeed(HOME_LIMIT);
  return (
    <Card className="flex flex-col gap-4 p-5">
      <CardTitle icon="bell" action={<MoreLink to="/notifications" label={t("ui.see_all")} />}>
        {t("home.latest")}
      </CardTitle>
      <QueryView
        query={{ ...feed, data: feed.data?.pages[0]?.data }}
        loading={<ListSkeleton rows={3} rowClassName="h-32" />}
      >
        {(items) =>
          items.length === 0 ? (
            <p className="text-[15px] text-muted">{t("notification.empty")}</p>
          ) : (
            <NotificationList items={items} />
          )
        }
      </QueryView>
    </Card>
  );
}

export function LatestAnnouncementsCard() {
  const feed = useAnnouncementFeed(ANNOUNCEMENT_LIMIT);
  return (
    <section className="flex flex-col gap-3">
      <div className="flex items-center justify-between gap-3">
        <h2 className="text-lg font-extrabold">{t("nav.announcements")}</h2>
        <MoreLink to="/announcements" label={t("ui.see_all")} />
      </div>
      <QueryView
        query={{ ...feed, data: feed.data?.pages[0]?.data }}
        loading={<ListSkeleton rows={3} rowClassName="h-32" />}
      >
        {(items) =>
          items.length === 0 ? (
            <p className="text-[15px] text-muted">{t("announcement.empty")}</p>
          ) : (
            [...items]
              .sort((a, b) => Number(b.pinned) - Number(a.pinned))
              .map((item) => <AnnouncementCard key={item.id} announcement={item} compact />)
          )
        }
      </QueryView>
    </section>
  );
}
