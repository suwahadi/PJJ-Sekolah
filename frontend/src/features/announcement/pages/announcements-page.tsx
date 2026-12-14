import { t } from "../../../shared/lib/i18n";
import { Button, ButtonLink } from "../../../shared/ui/button";
import { EmptyState, QueryView } from "../../../shared/ui/feedback";
import { PageHeader } from "../../../shared/ui/layout";
import { useMe } from "../../auth/api/auth";
import { useAnnouncementFeed, usePinnedAnnouncements } from "../api/announcements";
import { AnnouncementCard } from "../components/announcement-card";

export default function AnnouncementsPage() {
  const pinned = usePinnedAnnouncements();
  const feed = useAnnouncementFeed();
  const me = useMe();
  const canPost = me.data?.user.role === "teacher" || me.data?.user.role === "admin";
  const pinnedIds = new Set((pinned.data ?? []).map((item) => item.id));
  return (
    <div className="flex flex-col gap-6">
      <PageHeader
        title={t("nav.announcements")}
        description={t("announcement.page_intro")}
        actions={
          canPost ? (
            <>
              <ButtonLink to="/announcements/manage" icon="list">
                {t("announcement.managed_title")}
              </ButtonLink>
              <ButtonLink to="/announcements/new" variant="primary" icon="plus">
                {t("announcement.create_title")}
              </ButtonLink>
            </>
          ) : undefined
        }
      />
      {pinned.data && pinned.data.length > 0 && (
        <section className="flex flex-col gap-3" aria-label={t("announcement.pinned")}>
          {pinned.data.map((item) => (
            <AnnouncementCard key={item.id} announcement={item} />
          ))}
        </section>
      )}
      <QueryView query={{ ...feed, data: feed.data?.pages }}>
        {(pages) => {
          const items = pages.flatMap((page) => page.data).filter((item) => !pinnedIds.has(item.id));
          if (items.length === 0 && pinnedIds.size === 0) {
            return <EmptyState icon="megaphone" title={t("announcement.empty")} />;
          }
          return (
            <section className="flex flex-col gap-3">
              {items.map((item) => (
                <AnnouncementCard key={item.id} announcement={item} />
              ))}
              {feed.hasNextPage && (
                <Button
                  onClick={() => void feed.fetchNextPage()}
                  disabled={feed.isFetchingNextPage}
                  className="self-center"
                >
                  {t("ui.load_more")}
                </Button>
              )}
            </section>
          );
        }}
      </QueryView>
    </div>
  );
}
