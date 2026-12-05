import { afterEach, describe, expect, it } from "vitest";

import { currentMonth, fromDateTimeInput, setTimeZone, toDateTimeInput } from "./format";

describe("school time zone inputs", () => {
  afterEach(() => setTimeZone(undefined));

  it("round-trips a local input through UTC in the school zone", () => {
    setTimeZone("Asia/Jakarta");
    expect(fromDateTimeInput("2026-12-05T07:30")).toBe("2026-12-05T00:30:00.000Z");
    expect(toDateTimeInput("2026-12-05T00:30:00Z")).toBe("2026-12-05T07:30");
  });

  it("handles eastern Indonesia", () => {
    setTimeZone("Asia/Jayapura");
    expect(fromDateTimeInput("2026-01-01T01:00")).toBe("2025-12-31T16:00:00.000Z");
    expect(currentMonth(Date.parse("2025-12-31T16:00:00Z"))).toBe("2026-01");
  });

  it("returns empty strings for empty values", () => {
    expect(toDateTimeInput(null)).toBe("");
    expect(fromDateTimeInput("")).toBe("");
  });
});
