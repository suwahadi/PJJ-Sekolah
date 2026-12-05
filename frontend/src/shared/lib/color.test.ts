import { describe, expect, it } from "vitest";

import { brandPalette, contrast, parseHex } from "./color";

describe("brandPalette", () => {
  it("keeps a dark brand color and uses white text on it", () => {
    const palette = brandPalette("#12403C");
    expect(palette?.primary).toBe("#12403c");
    expect(palette?.on).toBe("#ffffff");
    expect(palette?.text).toBe("#12403c");
  });

  it("switches to dark text on a light brand color and darkens headings until readable", () => {
    const palette = brandPalette("#f4d03f");
    expect(palette?.on).toBe("#1b2a28");
    const text = parseHex(palette?.text ?? "");
    const canvas = parseHex("#f6f3ea");
    expect(text && canvas && contrast(text, canvas)).toBeGreaterThanOrEqual(4.5);
  });

  it("rejects values that are not six-digit hex colors", () => {
    expect(brandPalette("blue")).toBeNull();
    expect(brandPalette("#abc")).toBeNull();
  });
});
