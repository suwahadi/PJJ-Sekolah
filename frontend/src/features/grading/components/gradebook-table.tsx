import type { GradeRecap } from "../../../shared/api/types";
import { formatNumber } from "../../../shared/lib/format";
import { t } from "../../../shared/lib/i18n";
import { Badge, Card } from "../../../shared/ui/surface";

function cell(value: number | null): string {
  return value === null ? t("grade.none") : formatNumber(value, 1);
}

export function GradebookTable({ recap }: { recap: GradeRecap }) {
  return (
    <Card className="overflow-hidden">
      <div className="overflow-x-auto">
        <table className="w-full min-w-[720px] border-collapse text-base">
          <thead className="bg-subtle text-left text-xs font-bold tracking-wider whitespace-nowrap text-muted uppercase">
            <tr>
              <th scope="col" className="px-4 py-3">
                {t("grade.col_student")}
              </th>
              <th scope="col" className="px-4 py-3 text-right">
                {t("grade.assignments")}
              </th>
              <th scope="col" className="px-4 py-3 text-right">
                {t("grade.quizzes")}
              </th>
              <th scope="col" className="px-4 py-3 text-right">
                {t("grade.attendance")}
              </th>
              <th scope="col" className="px-4 py-3 text-right">
                {t("grade.final")}
              </th>
              <th scope="col" className="px-4 py-3">
                {t("grade.col_status")}
              </th>
            </tr>
          </thead>
          <tbody>
            {recap.students.map((row) => (
              <tr key={row.student_id} className="border-t border-line">
                <th scope="row" className="px-4 py-3 text-left font-bold">
                  {row.full_name}
                </th>
                <td className="px-4 py-3 text-right">{cell(row.assignment_avg)}</td>
                <td className="px-4 py-3 text-right">{cell(row.quiz_avg)}</td>
                <td className="px-4 py-3 text-right">{cell(row.attendance_pct)}</td>
                <td className="px-4 py-3 text-right text-base font-extrabold">
                  {formatNumber(row.final_score, 1)}
                </td>
                <td className="px-4 py-3">
                  <Badge tone={row.passed ? "ok" : "danger"}>
                    {row.passed ? t("grade.pass_short") : t("grade.fail_short")}
                  </Badge>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </Card>
  );
}
