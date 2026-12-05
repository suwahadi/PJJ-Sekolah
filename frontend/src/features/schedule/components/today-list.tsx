import type { TodaySchedule } from "../../../shared/api/types";
import { useMinuteTick } from "../../../shared/hooks/use-minute-tick";
import { formatTime } from "../../../shared/lib/format";
import { t } from "../../../shared/lib/i18n";
import { serverNow } from "../../../shared/lib/server-clock";
import { buttonClass } from "../../../shared/ui/button";
import { Icon } from "../../../shared/ui/icon";
import { Badge } from "../../../shared/ui/surface";

function phase(item: TodaySchedule): "live" | "later" | "done" {
  const now = serverNow();
  if (Date.parse(item.ends_at) <= now) {
    return "done";
  }
  return Date.parse(item.starts_at) <= now ? "live" : "later";
}

export function TodayList({ items, showClass }: { items: TodaySchedule[]; showClass: boolean }) {
  useMinuteTick();
  const sorted = [...items].sort((a, b) => a.starts_at.localeCompare(b.starts_at));
  return (
    <ul className="flex flex-col gap-3">
      {sorted.map((item) => {
        const state = phase(item);
        return (
          <li
            key={item.id}
            className="flex flex-wrap items-center gap-3 rounded-xl border border-line bg-white px-4 py-3"
          >
            <div className="w-16 shrink-0 sm:w-24">
              <p className="font-extrabold tabular-nums">{formatTime(item.starts_at)}</p>
              <p className="text-sm text-muted tabular-nums">{formatTime(item.ends_at)}</p>
            </div>
            <div className="min-w-0 flex-1">
              <p className="font-bold">{item.subject_name}</p>
              <p className="text-sm text-muted">{showClass ? item.class_name : item.teacher_name}</p>
            </div>
            <div className="w-full sm:w-auto">
              {state === "done" ? (
                <Badge tone="neutral">{t("schedule.done")}</Badge>
              ) : item.can_join && item.meeting_url ? (
                <a
                  href={item.meeting_url}
                  target="_blank"
                  rel="noopener noreferrer"
                  className={buttonClass("primary", "sm", "w-full sm:w-auto")}
                >
                  <Icon name="video" />
                  {t("schedule.join")}
                </a>
              ) : (
                <Badge tone={state === "live" ? "ok" : "info"}>
                  {state === "live"
                    ? t("schedule.live")
                    : t("schedule.opens_at", { time: formatTime(item.join_opens_at) })}
                </Badge>
              )}
            </div>
          </li>
        );
      })}
    </ul>
  );
}
