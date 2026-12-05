import { type MessageKey, t } from "../../../shared/lib/i18n";

const keys: Record<number, MessageKey> = {
  1: "weekday.1",
  2: "weekday.2",
  3: "weekday.3",
  4: "weekday.4",
  5: "weekday.5",
  6: "weekday.6",
  7: "weekday.7",
};

export function weekdayLabel(weekday: number): string {
  const key = keys[weekday];
  return key ? t(key) : String(weekday);
}

export const WEEKDAYS = [1, 2, 3, 4, 5, 6, 7];
