import { formatNumber } from "../../../shared/lib/format";
import { t } from "../../../shared/lib/i18n";
import { buttonClass } from "../../../shared/ui/button";
import { QueryView } from "../../../shared/ui/feedback";
import { Icon } from "../../../shared/ui/icon";
import { Card } from "../../../shared/ui/surface";
import { ledgerExportUrl, useLedger } from "../api/ledger";

export function LedgerView({ classId }: { classId: string }) {
  const ledger = useLedger(classId);
  return (
    <QueryView query={ledger}>
      {(data) => (
        <div className="flex flex-col gap-3">
          <div className="flex flex-wrap justify-end gap-2">
            <a href={ledgerExportUrl(classId, "xlsx")} className={buttonClass("secondary", "sm")} download>
              <Icon name="download" />
              {t("grade.export_xlsx")}
            </a>
            <a href={ledgerExportUrl(classId, "pdf")} className={buttonClass("secondary", "sm")} download>
              <Icon name="download" />
              {t("grade.export_pdf")}
            </a>
          </div>
          <Card className="overflow-hidden">
            <div className="overflow-x-auto">
              <table className="w-full border-collapse text-[15px]">
                <thead className="bg-subtle text-left text-xs font-bold tracking-wider text-muted uppercase">
                  <tr>
                    <th scope="col" className="sticky left-0 bg-subtle px-4 py-3">
                      {t("grade.col_student")}
                    </th>
                    {data.subjects.map((subject) => (
                      <th
                        key={subject.classroom_id}
                        scope="col"
                        className="px-3 py-3 text-right"
                        title={subject.name}
                      >
                        {subject.code}
                      </th>
                    ))}
                    <th scope="col" className="px-4 py-3 text-right">
                      {t("homeroom.average")}
                    </th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-line">
                  {data.rows.map((row) => (
                    <tr key={row.student_id}>
                      <th
                        scope="row"
                        className="sticky left-0 bg-surface px-4 py-3 text-left font-semibold whitespace-nowrap"
                      >
                        {row.full_name}
                      </th>
                      {row.scores.map((score, index) => (
                        <td
                          key={data.subjects[index]?.classroom_id ?? index}
                          className={
                            score !== null && score < data.threshold
                              ? "px-3 py-3 text-right font-bold text-danger tabular-nums"
                              : "px-3 py-3 text-right tabular-nums"
                          }
                        >
                          {score === null ? t("grade.none") : formatNumber(score, 0)}
                        </td>
                      ))}
                      <td className="px-4 py-3 text-right font-extrabold tabular-nums">
                        {row.average === null ? t("grade.none") : formatNumber(row.average, 1)}
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          </Card>
          <p className="text-sm text-muted">
            {t("homeroom.ledger_hint", { label: data.threshold_label, threshold: data.threshold })}
          </p>
        </div>
      )}
    </QueryView>
  );
}
