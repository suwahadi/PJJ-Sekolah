import { formatShortDate } from "../lib/format";
import { t } from "../lib/i18n";
import { Badge } from "./surface";

export function PublishBadge({
  state,
  publishAt,
}: {
  state: "draft" | "scheduled" | "published";
  publishAt: string | null;
}) {
  if (state === "draft") {
    return <Badge tone="neutral">{t("publish.draft")}</Badge>;
  }
  if (state === "scheduled" && publishAt) {
    return <Badge tone="warn">{t("publish.scheduled_at", { date: formatShortDate(publishAt) })}</Badge>;
  }
  return <Badge tone="ok">{t("publish.published")}</Badge>;
}
