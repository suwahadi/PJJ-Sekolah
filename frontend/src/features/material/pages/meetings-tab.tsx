import { Link } from "react-router";

import type { Meeting } from "../../../shared/api/types";
import { cn } from "../../../shared/lib/cn";
import { formatShortDate } from "../../../shared/lib/format";
import { t } from "../../../shared/lib/i18n";
import { EmptyState, QueryView } from "../../../shared/ui/feedback";
import { Badge, Card } from "../../../shared/ui/surface";
import { useClassroomContext } from "../../classroom/components/classroom-context";
import { ClassroomScheduleCard } from "../../schedule/components/classroom-schedule-card";
import { useMeetings } from "../api/meetings";
import { MeetingState } from "../components/meeting-state";
import { CreateBar } from "../../classroom/components/create-bar";

function MeetingBadge({ meeting, manage }: { meeting: Meeting; manage: boolean }) {
  if (manage) {
    return <MeetingState meeting={meeting} />;
  }
  return meeting.viewed ? null : <Badge tone="info">{t("meeting.new")}</Badge>;
}

function MeetingRow({ meeting, manage, latest }: { meeting: Meeting; manage: boolean; latest: boolean }) {
  const date = meeting.publish_at ?? meeting.created_at;
  const attachments = meeting.attachments?.length ?? 0;
  return (
    <Link to={`/meetings/${meeting.id}`} className="group block rounded-2xl">
      <Card className="flex items-center gap-4 px-4 py-4 transition-colors group-hover:border-line-strong md:px-5">
        <div
          className={cn(
            "w-16 shrink-0 rounded-xl py-2 text-center",
            latest ? "bg-brand text-brand-on" : "bg-brand-soft text-brand-text",
          )}
        >
          <div className="text-xs font-bold tracking-widest">{t("meeting.short")}</div>
          <div className="text-2xl leading-tight font-extrabold">{meeting.number}</div>
        </div>
        <div className="min-w-0 flex-1">
          <p className="text-[17px] leading-snug font-bold text-brand-text">{meeting.title}</p>
          <p className="mt-1 text-sm text-muted">
            {formatShortDate(date)}
            {attachments > 0 ? ` · ${t("meeting.attachments_count", { count: attachments })}` : ""}
            {meeting.video_embed_url ? ` · ${t("meeting.has_video")}` : ""}
          </p>
          <div className="mt-2 sm:hidden">
            <MeetingBadge meeting={meeting} manage={manage} />
          </div>
        </div>
        <div className="hidden shrink-0 sm:block">
          <MeetingBadge meeting={meeting} manage={manage} />
        </div>
      </Card>
    </Link>
  );
}

export default function MeetingsTab() {
  const { classroom } = useClassroomContext();
  const meetings = useMeetings(classroom.id);
  return (
    <div className="grid items-start gap-6 lg:grid-cols-[minmax(0,1fr)_340px]">
      <section aria-label={t("meeting.list_label")} className="flex flex-col gap-3">
        {classroom.can_manage && (
          <CreateBar to={`/classrooms/${classroom.id}/meetings/new`} label={t("meeting.create_title")} />
        )}
        <QueryView query={meetings}>
          {(items) =>
            items.length === 0 ? (
              <EmptyState icon="book" title={t("meeting.empty_title")}>
                {classroom.can_manage ? t("meeting.empty_teacher") : t("meeting.empty_student")}
              </EmptyState>
            ) : (
              [...items]
                .sort((a, b) => b.number - a.number)
                .map((meeting, index) => (
                  <MeetingRow
                    key={meeting.id}
                    meeting={meeting}
                    manage={classroom.can_manage}
                    latest={index === 0}
                  />
                ))
            )
          }
        </QueryView>
      </section>
      <aside className="flex flex-col gap-6">
        <ClassroomScheduleCard classroomId={classroom.id} />
      </aside>
    </div>
  );
}
