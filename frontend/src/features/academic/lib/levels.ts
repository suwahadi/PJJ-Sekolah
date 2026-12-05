import type { PublicSettings } from "../../../shared/api/types";

type Level = NonNullable<PublicSettings["academic.level"]>;

const gradeRanges: Record<Level, [number, number]> = {
  sd: [1, 6],
  smp: [7, 9],
  sma: [10, 12],
  smk: [10, 12],
};

export function gradeLevels(level: Level | undefined): number[] {
  const [from, to] = gradeRanges[level ?? "smp"];
  return Array.from({ length: to - from + 1 }, (_, index) => from + index);
}

export function hasMajors(level: Level | undefined): boolean {
  return level === "sma" || level === "smk";
}
