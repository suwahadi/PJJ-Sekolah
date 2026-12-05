const LOCALE = "id-ID";

let zone: string | undefined;

export function setTimeZone(value: string | undefined) {
  zone = value || undefined;
}

function opts(options: Intl.DateTimeFormatOptions): Intl.DateTimeFormatOptions {
  return zone ? { ...options, timeZone: zone } : options;
}

function toDate(value: string | Date): Date {
  return typeof value === "string" ? new Date(value) : value;
}

export function formatDate(value: string | Date): string {
  return new Intl.DateTimeFormat(
    LOCALE,
    opts({ weekday: "long", day: "numeric", month: "long", year: "numeric" }),
  ).format(toDate(value));
}

export function formatShortDate(value: string | Date): string {
  return new Intl.DateTimeFormat(LOCALE, opts({ day: "numeric", month: "short", year: "numeric" })).format(
    toDate(value),
  );
}

export function formatDateTime(value: string | Date): string {
  return new Intl.DateTimeFormat(
    LOCALE,
    opts({ day: "numeric", month: "short", year: "numeric", hour: "2-digit", minute: "2-digit" }),
  ).format(toDate(value));
}

export function formatTime(value: string | Date): string {
  return new Intl.DateTimeFormat(LOCALE, opts({ hour: "2-digit", minute: "2-digit" })).format(toDate(value));
}

export function formatClockTime(value: string): string {
  return value.slice(0, 5).replace(":", ".");
}

export function formatPlainShortDate(value: string): string {
  const [y, m, d] = value.split("-").map(Number);
  return new Intl.DateTimeFormat(LOCALE, {
    day: "numeric",
    month: "short",
    year: "numeric",
    timeZone: "UTC",
  }).format(new Date(Date.UTC(y ?? 1970, (m ?? 1) - 1, d ?? 1)));
}

export function formatPlainDate(value: string): string {
  const [y, m, d] = value.split("-").map(Number);
  return new Intl.DateTimeFormat(LOCALE, {
    weekday: "long",
    day: "numeric",
    month: "long",
    year: "numeric",
    timeZone: "UTC",
  }).format(new Date(Date.UTC(y ?? 1970, (m ?? 1) - 1, d ?? 1)));
}

export function formatNumber(value: number, digits = 0): string {
  return new Intl.NumberFormat(LOCALE, { maximumFractionDigits: digits, minimumFractionDigits: 0 }).format(
    value,
  );
}

export function formatBytes(bytes: number): string {
  const units = ["B", "KB", "MB", "GB", "TB"];
  let value = bytes;
  let unit = 0;
  while (value >= 1024 && unit < units.length - 1) {
    value /= 1024;
    unit += 1;
  }
  return `${formatNumber(value, unit === 0 ? 0 : 1)} ${units[unit]}`;
}

const pad2 = (value: number) => String(value).padStart(2, "0");

function zoneParts(date: Date): [number, number, number, number, number] {
  if (!zone) {
    return [date.getFullYear(), date.getMonth() + 1, date.getDate(), date.getHours(), date.getMinutes()];
  }
  const parts = new Intl.DateTimeFormat("en-US", {
    timeZone: zone,
    hourCycle: "h23",
    year: "numeric",
    month: "2-digit",
    day: "2-digit",
    hour: "2-digit",
    minute: "2-digit",
  }).formatToParts(date);
  const pick = (type: Intl.DateTimeFormatPartTypes) =>
    Number(parts.find((part) => part.type === type)?.value);
  return [pick("year"), pick("month"), pick("day"), pick("hour"), pick("minute")];
}

export function toDateTimeInput(value: string | null | undefined): string {
  if (!value) {
    return "";
  }
  const [y, m, d, h, min] = zoneParts(new Date(value));
  return `${y}-${pad2(m)}-${pad2(d)}T${pad2(h)}:${pad2(min)}`;
}

export function fromDateTimeInput(value: string): string {
  if (!value) {
    return "";
  }
  if (!zone) {
    return new Date(value).toISOString();
  }
  const [datePart = "", timePart = ""] = value.split("T");
  const [y = 1970, m = 1, d = 1] = datePart.split("-").map(Number);
  const [h = 0, min = 0] = timePart.split(":").map(Number);
  const wanted = Date.UTC(y, m - 1, d, h, min);
  let guess = wanted;
  for (let step = 0; step < 2; step += 1) {
    const [gy, gm, gd, gh, gmin] = zoneParts(new Date(guess));
    guess += wanted - Date.UTC(gy, gm - 1, gd, gh, gmin);
  }
  return new Date(guess).toISOString();
}

export function currentMonth(now: number): string {
  const [y, m] = zoneParts(new Date(now));
  return `${y}-${pad2(m)}`;
}
