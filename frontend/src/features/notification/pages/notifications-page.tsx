import { t } from "../../../shared/lib/i18n";
import { Button } from "../../../shared/ui/button";
import { EmptyState, QueryView } from "../../../shared/ui/feedback";
import { PageHeader } from "../../../shared/ui/layout";
import { useMarkRead, useNotificationFeed, useUnreadCount } from "../api/notifications";
import { NotificationList } from "../components/notification-list";

export default function NotificationsPage() {
  const feed = useNotificationFeed();
  const unread = useUnreadCount();
  const markRead = useMarkRead();
  return (
    <div className="flex max-w-3xl flex-col gap-6">
      <PageHeader
        title={t("nav.notifications")}
        actions={
          (unread.data ?? 0) > 0 ? (
            <Button icon="check" onClick={() => markRead.mutate({ all: true })} disabled={markRead.isPending}>
              {t("notification.mark_all")}
            </Button>
          ) : undefined
        }
      />
      <QueryView query={{ ...feed, data: feed.data?.pages }}>
        {(pages) => {
          const items = pages.flatMap((page) => page.data);
          if (items.length === 0) {
            return <EmptyState icon="bell" title={t("notification.empty")} />;
          }
          return (
            <div className="flex flex-col gap-4">
              <NotificationList items={items} />
              {feed.hasNextPage && (
                <Button
                  onClick={() => void feed.fetchNextPage()}
                  disabled={feed.isFetchingNextPage}
                  className="self-center"
                >
                  {t("ui.load_more")}
                </Button>
              )}
            </div>
          );
        }}
      </QueryView>
    </div>
  );
}
