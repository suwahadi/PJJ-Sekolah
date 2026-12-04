let offsetMs = 0;

export function syncFromHeader(
  headerValue: string | null,
  requestStartedAt: number,
  receivedAt: number,
): void {
  if (!headerValue) {
    return;
  }
  const serverMs = Date.parse(headerValue);
  if (Number.isNaN(serverMs)) {
    return;
  }
  const midpoint = requestStartedAt + (receivedAt - requestStartedAt) / 2;
  offsetMs = serverMs - midpoint;
}

export function serverNow(): number {
  return Date.now() + offsetMs;
}

export function remainingMs(deadlineIso: string): number {
  return Math.max(0, Date.parse(deadlineIso) - serverNow());
}

export function clockOffsetMs(): number {
  return offsetMs;
}

export function resetClockForTests(): void {
  offsetMs = 0;
}
