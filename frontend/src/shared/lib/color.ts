type RGB = [number, number, number];

const WHITE: RGB = [255, 255, 255];
const BLACK: RGB = [0, 0, 0];
const INK: RGB = [27, 42, 40];
const CANVAS: RGB = [246, 243, 234];
const MIN_TEXT_CONTRAST = 4.5;
const DARKEN_STEP = 0.05;
const SOFT_TINT = 0.9;

export interface BrandPalette {
  primary: string;
  on: string;
  text: string;
  soft: string;
}

export function parseHex(value: string): RGB | null {
  const match = /^#?([0-9a-f]{6})$/i.exec(value.trim());
  if (!match?.[1]) {
    return null;
  }
  const n = Number.parseInt(match[1], 16);
  return [(n >> 16) & 255, (n >> 8) & 255, n & 255];
}

export function toHex([r, g, b]: RGB): string {
  return `#${[r, g, b].map((c) => Math.round(c).toString(16).padStart(2, "0")).join("")}`;
}

function channel(c: number): number {
  const s = c / 255;
  return s <= 0.03928 ? s / 12.92 : ((s + 0.055) / 1.055) ** 2.4;
}

function luminance([r, g, b]: RGB): number {
  return 0.2126 * channel(r) + 0.7152 * channel(g) + 0.0722 * channel(b);
}

export function contrast(a: RGB, b: RGB): number {
  const [hi, lo] = [luminance(a), luminance(b)].sort((x, y) => y - x) as [number, number];
  return (hi + 0.05) / (lo + 0.05);
}

function mix(a: RGB, b: RGB, weight: number): RGB {
  return [
    a[0] * (1 - weight) + b[0] * weight,
    a[1] * (1 - weight) + b[1] * weight,
    a[2] * (1 - weight) + b[2] * weight,
  ];
}

function readableOn(background: RGB, base: RGB): RGB {
  let current = base;
  for (let w = DARKEN_STEP; contrast(current, background) < MIN_TEXT_CONTRAST && w <= 1; w += DARKEN_STEP) {
    current = mix(base, BLACK, w);
  }
  return current;
}

export function brandPalette(hex: string): BrandPalette | null {
  const primary = parseHex(hex);
  if (!primary) {
    return null;
  }
  const on = contrast(WHITE, primary) >= MIN_TEXT_CONTRAST ? WHITE : INK;
  return {
    primary: toHex(primary),
    on: toHex(on),
    text: toHex(readableOn(CANVAS, primary)),
    soft: toHex(mix(primary, WHITE, SOFT_TINT)),
  };
}
