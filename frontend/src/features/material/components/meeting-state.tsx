import type { Meeting } from "../../../shared/api/types";
import { t } from "../../../shared/lib/i18n";
import { PublishBadge } from "../../../shared/ui/publish-badge";
import { Badge } from "../../../shared/ui/surface";

export function MeetingState({ meeting }: { meeting: Pick<Meeting, "state" | "publish_at" | "view_count"> }) {
  if (meeting.state !== "published") {
    return <PublishBadge state={meeting.state} publishAt={meeting.publish_at} />;
  }
  return <Badge tone="ok">{t("meeting.views", { count: meeting.view_count ?? 0 })}</Badge>;
}
