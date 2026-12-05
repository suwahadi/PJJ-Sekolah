import { formatClockTime } from "../../../shared/lib/format";
import { t } from "../../../shared/lib/i18n";
import { Icon } from "../../../shared/ui/icon";
import { Card, CardTitle } from "../../../shared/ui/surface";
import { useClassroomSchedules } from "../api/schedules";
import { weekdayLabel } from "../lib/weekday";

export function ClassroomScheduleCard({ classroomId }: { classroomId: string }) {
  const schedules = useClassroomSchedules(classroomId);
  const items = [...(schedules.data ?? [])].sort(
    (a, b) => a.weekday - b.weekday || a.start_time.localeCompare(b.start_time),
  );
  return (
    <Card className="flex flex-col gap-4 p-5">
      <CardTitle icon="calendar">{t("schedule.online_class")}</CardTitle>
      {items.length === 0 ? (
        <p className="text-[15px] text-muted">{t("schedule.none_for_classroom")}</p>
      ) : (
        <ul className="flex flex-col gap-3">
          {items.map((item) => (
            <li key={item.id} className="flex flex-col gap-1.5 rounded-xl bg-brand-soft px-4 py-3">
              <span className="font-extrabold">
                {t("schedule.slot", {
                  day: weekdayLabel(item.weekday),
                  start: formatClockTime(item.start_time),
                  end: formatClockTime(item.end_time),
                })}
              </span>
              {item.meeting_url && (
                <a
                  href={item.meeting_url}
                  target="_blank"
                  rel="noopener noreferrer"
                  className="flex min-h-11 items-center gap-2 text-sm font-semibold break-all text-brand-text underline underline-offset-4"
                >
                  <Icon name="link" className="size-4" />
                  {item.meeting_url.replace(/^https?:\/\//, "")}
                </a>
              )}
            </li>
          ))}
        </ul>
      )}
    </Card>
  );
}
