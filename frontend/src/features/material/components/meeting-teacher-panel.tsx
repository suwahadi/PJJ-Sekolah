import { useState } from "react";
import { useNavigate } from "react-router";

import type { Meeting } from "../../../shared/api/types";
import { errorMessage } from "../../../shared/lib/errors";
import { formatDateTime } from "../../../shared/lib/format";
import { t } from "../../../shared/lib/i18n";
import { Button, ButtonLink } from "../../../shared/ui/button";
import { QueryView } from "../../../shared/ui/feedback";
import { ConfirmDialog } from "../../../shared/ui/layout";
import { Alert, Card, CardTitle } from "../../../shared/ui/surface";
import { AttendanceManager } from "../../attendance/components/attendance-manager";
import { useDeleteMeeting, useMeetingViews } from "../api/meetings";
import { MeetingState } from "./meeting-state";

function Views({ meetingId }: { meetingId: string }) {
  const views = useMeetingViews(meetingId);
  return (
    <Card className="flex flex-col gap-3 p-5">
      <CardTitle icon="eye">{t("meeting.views_title")}</CardTitle>
      <QueryView query={views}>
        {(items) => {
          const seen = items.filter((item) => item.view_count > 0);
          const unseen = items.filter((item) => item.view_count === 0);
          return (
            <div className="flex flex-col gap-3">
              <p className="text-[15px] font-semibold">
                {t("meeting.views_summary", { seen: seen.length, total: items.length })}
              </p>
              {unseen.length > 0 && (
                <div>
                  <p className="mb-1.5 text-sm font-semibold text-muted">{t("meeting.not_seen")}</p>
                  <p className="text-[15px] leading-relaxed">
                    {unseen.map((item) => item.full_name).join(", ")}
                  </p>
                </div>
              )}
              {seen.length > 0 && (
                <ul className="flex flex-col divide-y divide-line">
                  {seen.map((item) => (
                    <li
                      key={item.student_id}
                      className="flex flex-wrap items-baseline justify-between gap-2 py-2"
                    >
                      <span className="text-[15px] font-semibold">{item.full_name}</span>
                      <span className="text-sm text-muted">
                        {item.last_viewed_at ? formatDateTime(item.last_viewed_at) : ""}
                      </span>
                    </li>
                  ))}
                </ul>
              )}
            </div>
          );
        }}
      </QueryView>
    </Card>
  );
}

export function MeetingTeacherPanel({ meeting }: { meeting: Meeting }) {
  const navigate = useNavigate();
  const remove = useDeleteMeeting(meeting.classroom_id);
  const [confirming, setConfirming] = useState(false);
  return (
    <>
      <Card className="flex flex-col gap-3 p-5">
        <div className="flex items-center justify-between gap-3">
          <MeetingState meeting={meeting} />
        </div>
        <div className="grid grid-cols-2 gap-2.5">
          <ButtonLink to={`/meetings/${meeting.id}/edit`} icon="edit">
            {t("ui.edit")}
          </ButtonLink>
          <Button variant="danger" icon="trash" onClick={() => setConfirming(true)}>
            {t("ui.delete")}
          </Button>
        </div>
        {remove.isError && <Alert tone="danger">{errorMessage(remove.error)}</Alert>}
      </Card>
      <AttendanceManager meetingId={meeting.id} />
      <Views meetingId={meeting.id} />
      <ConfirmDialog
        open={confirming}
        title={t("meeting.delete_title")}
        message={t("meeting.delete_confirm")}
        confirmLabel={t("ui.delete")}
        danger
        pending={remove.isPending}
        onConfirm={() =>
          remove.mutate(meeting.id, {
            onSuccess: () => void navigate(`/classrooms/${meeting.classroom_id}`, { replace: true }),
          })
        }
        onClose={() => setConfirming(false)}
      />
    </>
  );
}
