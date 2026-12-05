import { useRefetchAt } from "../../../shared/hooks/use-refetch-at";
import { errorMessage } from "../../../shared/lib/errors";
import { formatTime } from "../../../shared/lib/format";
import { t } from "../../../shared/lib/i18n";
import { Button } from "../../../shared/ui/button";
import { ErrorState } from "../../../shared/ui/feedback";
import { Icon } from "../../../shared/ui/icon";
import { Alert, Badge, Card } from "../../../shared/ui/surface";
import { useCheckIn, useMeetingAttendance } from "../api/attendance";
import { attendanceLabel, attendanceTone } from "./attendance-status";

export function CheckInCard({ meetingId }: { meetingId: string }) {
  const attendance = useMeetingAttendance(meetingId);
  const checkIn = useCheckIn(meetingId);
  const view = attendance.data;
  useRefetchAt([view?.session.opens_at, view?.session.closes_at], attendance.refetch);
  if (attendance.isError) {
    return <ErrorState error={attendance.error} onRetry={() => void attendance.refetch()} />;
  }
  if (!view) {
    return null;
  }
  const record = view.my_record;
  return (
    <Card className="flex flex-col gap-3 p-5">
      <div className="flex flex-wrap items-center gap-3">
        <span className="grid size-11 place-items-center rounded-xl bg-brand-soft text-brand-text">
          <Icon name="attendance" />
        </span>
        <div className="min-w-0 flex-1">
          <h2 className="text-lg font-extrabold">{t("attendance.title")}</h2>
          <p className="text-base text-muted">
            {record
              ? t("attendance.recorded_at", { time: formatTime(record.recorded_at) })
              : view.is_open
                ? t("attendance.open_until", { time: formatTime(view.session.closes_at) })
                : t("attendance.closed")}
          </p>
        </div>
        {record ? (
          <Badge tone={attendanceTone[record.status]}>{t(attendanceLabel[record.status])}</Badge>
        ) : (
          view.is_open && (
            <Button
              variant="accent"
              icon="check"
              onClick={() => checkIn.mutate(view.session.id)}
              disabled={checkIn.isPending}
              className="w-full sm:w-auto"
            >
              {t("attendance.check_in")}
            </Button>
          )
        )}
      </div>
      {checkIn.isError && <Alert tone="danger">{errorMessage(checkIn.error)}</Alert>}
    </Card>
  );
}
