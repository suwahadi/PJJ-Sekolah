import type { GradeRecap, StudentGrade } from "../../../shared/api/types";
import { formatNumber } from "../../../shared/lib/format";
import { t } from "../../../shared/lib/i18n";
import { Badge } from "../../../shared/ui/surface";
import { hasGrades } from "../lib/graded";

function Component({
  label,
  value,
  weight,
  count,
}: {
  label: string;
  value: number | null;
  weight: number;
  count: number;
}) {
  const width = value === null ? 0 : Math.max(0, Math.min(100, value));
  return (
    <div className="flex flex-col gap-1.5">
      <div className="flex items-baseline justify-between gap-3 text-[15px]">
        <span className="font-semibold">
          {label} <span className="text-sm font-normal text-muted">{t("grade.weight", { weight })}</span>
        </span>
        <span className="font-extrabold">{value === null ? t("grade.none") : formatNumber(value, 1)}</span>
      </div>
      <div className="h-2.5 overflow-hidden rounded-full bg-line" aria-hidden="true">
        <div className="h-full rounded-full bg-brand" style={{ width: `${width}%` }} />
      </div>
      <span className="text-[13px] text-muted">{t("grade.items_counted", { count })}</span>
    </div>
  );
}

export function GradeBreakdown({ recap, row }: { recap: GradeRecap; row: StudentGrade }) {
  const graded = hasGrades(row);
  return (
    <div className="flex flex-col gap-5">
      <div className="flex flex-wrap items-end justify-between gap-3">
        <div>
          <p className="text-sm font-semibold text-muted">{t("grade.final")}</p>
          <p className="text-5xl font-extrabold tracking-tight text-brand-text">
            {graded ? formatNumber(row.final_score, 1) : t("grade.none")}
          </p>
        </div>
        {graded && (
          <Badge tone={row.passed ? "ok" : "danger"}>
            {row.passed
              ? t("grade.passed", { label: recap.threshold_label, threshold: recap.threshold })
              : t("grade.not_passed", { label: recap.threshold_label, threshold: recap.threshold })}
          </Badge>
        )}
      </div>
      <Component
        label={t("grade.assignments")}
        value={row.assignment_avg}
        weight={recap.weights.assignment}
        count={row.assignment_count}
      />
      <Component
        label={t("grade.quizzes")}
        value={row.quiz_avg}
        weight={recap.weights.quiz}
        count={row.quiz_count}
      />
      <Component
        label={t("grade.attendance")}
        value={row.attendance_pct}
        weight={recap.weights.attendance}
        count={row.attendance_count}
      />
    </div>
  );
}
