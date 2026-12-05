import type { Classroom, Schedule } from "../../../shared/api/types";
import { formatClockTime } from "../../../shared/lib/format";
import { t } from "../../../shared/lib/i18n";
import { EmptyState, QueryView } from "../../../shared/ui/feedback";
import { PageHeader } from "../../../shared/ui/layout";
import { Card, CardTitle } from "../../../shared/ui/surface";
import { useMe } from "../../auth/api/auth";
import { useClassrooms } from "../../classroom/api/classrooms";
import { useSchedulesFor, useTodaySchedules } from "../api/schedules";
import { TodayList } from "../components/today-list";
import { weekdayLabel } from "../lib/weekday";

const WEEKDAYS = [1, 2, 3, 4, 5, 6, 7];

function Weekly({ classrooms, showClass }: { classrooms: Classroom[]; showClass: boolean }) {
  const results = useSchedulesFor(classrooms);
  const byId = new Map(classrooms.map((classroom) => [classroom.id, classroom]));
  const slots: Schedule[] = results.flatMap((result) => result.data ?? []);
  const days = WEEKDAYS.map((day) => ({
    day,
    slots: slots
      .filter((slot) => slot.weekday === day)
      .sort((a, b) => a.start_time.localeCompare(b.start_time)),
  })).filter((entry) => entry.slots.length > 0);
  if (days.length === 0) {
    return <EmptyState icon="calendar" title={t("schedule.empty_week")} />;
  }
  return (
    <div className="grid gap-4 md:grid-cols-2 xl:grid-cols-3">
      {days.map(({ day, slots: daySlots }) => (
        <Card key={day} className="flex flex-col gap-3 p-5">
          <h3 className="text-lg font-extrabold">{weekdayLabel(day)}</h3>
          <ul className="flex flex-col divide-y divide-line">
            {daySlots.map((slot) => {
              const classroom = byId.get(slot.classroom_id);
              return (
                <li key={slot.id} className="flex gap-3 py-2.5">
                  <span className="w-24 shrink-0 text-sm font-bold tabular-nums">
                    {formatClockTime(slot.start_time)}–{formatClockTime(slot.end_time)}
                  </span>
                  <span className="min-w-0">
                    <span className="block font-semibold">{classroom?.subject_name}</span>
                    <span className="block text-sm text-muted">
                      {showClass ? classroom?.class_name : classroom?.teacher_name}
                    </span>
                  </span>
                </li>
              );
            })}
          </ul>
        </Card>
      ))}
    </div>
  );
}

export default function SchedulePage() {
  const today = useTodaySchedules();
  const classrooms = useClassrooms();
  const me = useMe();
  const showClass = me.data?.user.role !== "student";
  return (
    <div className="flex flex-col gap-6">
      <PageHeader title={t("nav.schedule")} />
      <Card className="flex flex-col gap-4 p-5">
        <CardTitle icon="clock">{t("schedule.today")}</CardTitle>
        <QueryView query={today}>
          {(items) =>
            items.length === 0 ? (
              <p className="text-[15px] text-muted">{t("schedule.none_today")}</p>
            ) : (
              <TodayList items={items} showClass={showClass} />
            )
          }
        </QueryView>
      </Card>
      <section className="flex flex-col gap-4">
        <h2 className="text-xl font-extrabold">{t("schedule.weekly")}</h2>
        <QueryView query={classrooms}>
          {(items) => <Weekly classrooms={items} showClass={showClass} />}
        </QueryView>
      </section>
    </div>
  );
}
