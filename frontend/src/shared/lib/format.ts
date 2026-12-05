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
