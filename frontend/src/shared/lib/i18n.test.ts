import { describe, expect, it } from "vitest";

import messages from "../../locales/id.json";
import { t } from "./i18n";

const sources = import.meta.glob<string>(["../../**/*.ts", "../../**/*.tsx", "!../../**/*.test.ts"], {
  query: "?raw",
  import: "default",
  eager: true,
});

describe("i18n", () => {
  it("interpolates parameters", () => {
    expect(t("exam.violation_warning", { count: 1, limit: 3 })).toContain("1 dari 3");
  });

  it("has a message for every key used in the source", () => {
    const keys = new Set(Object.keys(messages));
    const used = Object.values(sources).flatMap((source) =>
      [...source.matchAll(/\bt\("([a-z_.]+)"/g)].map((match) => match[1] ?? ""),
    );
    expect(used.length).toBeGreaterThan(0);
    for (const key of used) {
      expect(keys.has(key), key).toBe(true);
    }
  });
});
