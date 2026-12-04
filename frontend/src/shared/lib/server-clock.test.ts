import { afterEach, describe, expect, it, vi } from "vitest";

import { remainingMs, resetClockForTests, serverNow, syncFromHeader } from "./server-clock";

afterEach(() => {
  resetClockForTests();
  vi.useRealTimers();
});

describe("server clock", () => {
  it("ignores the device clock when computing remaining time", () => {
    vi.useFakeTimers();
    vi.setSystemTime(new Date("2026-12-07T08:00:00Z"));
    syncFromHeader("2026-12-07T09:00:00Z", Date.now(), Date.now());
    expect(new Date(serverNow()).toISOString()).toBe("2026-12-07T09:00:00.000Z");
    expect(remainingMs("2026-12-07T09:10:00Z")).toBe(10 * 60 * 1000);
  });

  it("never reports negative remaining time", () => {
    expect(remainingMs("2000-01-01T00:00:00Z")).toBe(0);
  });
});
