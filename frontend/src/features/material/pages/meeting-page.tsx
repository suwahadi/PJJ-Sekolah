import { useParams } from "react-router";

import { formatDate } from "../../../shared/lib/format";
import { t } from "../../../shared/lib/i18n";
import { QueryView, Loading } from "../../../shared/ui/feedback";
import { PageHeader } from "../../../shared/ui/layout";
import { Card, CardTitle } from "../../../shared/ui/surface";
import { CheckInCard } from "../../attendance/components/check-in-card";
import { useClassroom } from "../../classroom/api/classrooms";
import { FileList } from "../../upload/components/file-list";
import { useMeeting } from "../api/meetings";
import { MeetingTeacherPanel } from "../components/meeting-teacher-panel";

export default function MeetingPage() {
  const { meetingId = "" } = useParams();
  const meeting = useMeeting(meetingId);
  const classroom = useClassroom(meeting.data?.classroom_id ?? "");
  return (
    <QueryView query={meeting}>
      {(data) => {
        const room = classroom.data;
        const crumbs = room
          ? [
              { label: t("nav.classrooms"), to: "/classrooms" },
              { label: `${room.subject_name} · ${room.class_name}`, to: `/classrooms/${room.id}` },
            ]
          : [{ label: t("nav.classrooms"), to: "/classrooms" }];
        return (
          <div className="flex flex-col gap-6">
            <PageHeader
              crumbs={crumbs}
              eyebrow={t("meeting.eyebrow", {
                number: data.number,
                date: formatDate(data.publish_at ?? data.created_at),
              })}
              title={data.title}
            />
            <div className="grid items-start gap-6 lg:grid-cols-[minmax(0,1fr)_340px]">
              <div className="flex flex-col gap-6">
                {data.video_embed_url && (
                  <div className="aspect-video overflow-hidden rounded-2xl border border-line bg-black">
                    <iframe
                      src={data.video_embed_url}
                      title={t("meeting.video_title", { title: data.title })}
                      loading="lazy"
                      allow="accelerometer; encrypted-media; gyroscope; picture-in-picture; fullscreen"
                      referrerPolicy="strict-origin-when-cross-origin"
                      className="size-full"
                    />
                  </div>
                )}
                {data.content && (
                  <Card className="p-5 md:p-7">
                    <div className="text-[17px] leading-relaxed whitespace-pre-line text-ink">
                      {data.content}
                    </div>
                  </Card>
                )}
                {data.attachments && data.attachments.length > 0 && (
                  <Card className="flex flex-col gap-4 p-5">
                    <CardTitle icon="file">{t("meeting.attachments")}</CardTitle>
                    <FileList files={data.attachments} />
                  </Card>
                )}
              </div>
              <aside className="order-first flex flex-col gap-6 lg:order-none">
                {!room ? (
                  <Loading />
                ) : room.can_manage ? (
                  <MeetingTeacherPanel meeting={data} />
                ) : (
                  <CheckInCard meetingId={data.id} />
                )}
              </aside>
            </div>
          </div>
        );
      }}
    </QueryView>
  );
}
