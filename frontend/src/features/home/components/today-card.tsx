import { t } from "../../../shared/lib/i18n";
import { QueryView } from "../../../shared/ui/feedback";
import { Card, CardTitle } from "../../../shared/ui/surface";
import { useTodaySchedules } from "../../schedule/api/schedules";
import { TodayList } from "../../schedule/components/today-list";

export function TodayCard({ showClass }: { showClass: boolean }) {
  const today = useTodaySchedules();
  return (
    <Card className="flex flex-col gap-4 p-5">
      <CardTitle icon="calendar">{t("schedule.today")}</CardTitle>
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
  );
}
