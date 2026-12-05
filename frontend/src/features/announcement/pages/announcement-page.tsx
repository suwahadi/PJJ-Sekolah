import { useParams } from "react-router";

import { formatDateTime } from "../../../shared/lib/format";
import { t } from "../../../shared/lib/i18n";
import { QueryView } from "../../../shared/ui/feedback";
import { PageHeader } from "../../../shared/ui/layout";
import { Card } from "../../../shared/ui/surface";
import { useAnnouncement } from "../api/announcements";
import { audienceLabel } from "../components/announcement-card";

export default function AnnouncementPage() {
  const { announcementId = "" } = useParams();
  const announcement = useAnnouncement(announcementId);
  return (
    <QueryView query={announcement}>
      {(data) => (
        <div className="flex max-w-3xl flex-col gap-6">
          <PageHeader
            crumbs={[{ label: t("nav.announcements"), to: "/announcements" }]}
            eyebrow={`${data.author.full_name} · ${formatDateTime(data.visible_from)}`}
            title={data.title}
            meta={<span>{audienceLabel(data)}</span>}
          />
          <Card className="p-5 md:p-7">
            <p className="text-[17px] leading-relaxed whitespace-pre-line">{data.body}</p>
          </Card>
        </div>
      )}
    </QueryView>
  );
}
