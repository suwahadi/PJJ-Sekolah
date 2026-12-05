import { useState } from "react";

import { currentMonth, formatNumber } from "../../../shared/lib/format";
import { t } from "../../../shared/lib/i18n";
import { serverNow } from "../../../shared/lib/server-clock";
import { buttonClass } from "../../../shared/ui/button";
import { EmptyState, QueryView } from "../../../shared/ui/feedback";
import { TextField } from "../../../shared/ui/field";
import { Icon } from "../../../shared/ui/icon";
import { Card } from "../../../shared/ui/surface";
import { useClassroomContext } from "../../classroom/components/classroom-context";
import { reportExportUrl, useAttendanceReport } from "../../report/api/reports";

export default function AttendanceTab() {
  const { classroom } = useClassroomContext();
  const [month, setMonth] = useState(() => currentMonth(serverNow()));
  const report = useAttendanceReport({ classroom_id: classroom.id }, month);
  const exportParams = (format: string) => ({ classroom_id: classroom.id, month, format });
  return (
    <div className="flex flex-col gap-4">
      <Card className="flex flex-wrap items-end gap-3 p-4">
        <TextField
          type="month"
          label={t("attendance.month")}
          value={month}
          onChange={(event) => event.target.value && setMonth(event.target.value)}
          wrapperClassName="w-48"
        />
        <div className="ml-auto flex flex-wrap gap-2">
          <a
            href={reportExportUrl("attendance-monthly", exportParams("xlsx"))}
            className={buttonClass("secondary", "sm")}
            download
          >
            <Icon name="download" />
            {t("grade.export_xlsx")}
          </a>
          <a
            href={reportExportUrl("attendance-monthly", exportParams("pdf"))}
            className={buttonClass("secondary", "sm")}
            download
          >
            <Icon name="download" />
            {t("grade.export_pdf")}
          </a>
        </div>
      </Card>
      <QueryView query={report}>
        {(data) =>
          data.sessions === 0 ? (
            <EmptyState icon="attendance" title={t("attendance.no_sessions")} />
          ) : (
            <Card className="overflow-hidden">
              <p className="border-b border-line px-4 py-3 text-sm font-semibold text-muted">
                {t("attendance.sessions_count", { count: data.sessions })}
              </p>
              <div className="overflow-x-auto">
                <table className="w-full min-w-[560px] border-collapse text-[15px]">
                  <thead className="bg-subtle text-left text-xs font-bold tracking-wider text-muted uppercase">
                    <tr>
                      <th scope="col" className="px-4 py-3">
                        {t("grade.col_student")}
                      </th>
                      <th scope="col" className="px-3 py-3 text-right" title={t("attendance.status_present")}>
                        {t("attendance.short_present")}
                      </th>
                      <th scope="col" className="px-3 py-3 text-right" title={t("attendance.status_excused")}>
                        {t("attendance.short_excused")}
                      </th>
                      <th scope="col" className="px-3 py-3 text-right" title={t("attendance.status_sick")}>
                        {t("attendance.short_sick")}
                      </th>
                      <th scope="col" className="px-3 py-3 text-right" title={t("attendance.status_absent")}>
                        {t("attendance.short_absent")}
                      </th>
                      <th scope="col" className="px-4 py-3 text-right">
                        {t("attendance.rate")}
                      </th>
                    </tr>
                  </thead>
                  <tbody className="divide-y divide-line">
                    {data.students.map((row) => (
                      <tr key={row.student_id}>
                        <th scope="row" className="px-4 py-3 text-left font-semibold">
                          {row.full_name}
                        </th>
                        <td className="px-3 py-3 text-right tabular-nums">{row.present}</td>
                        <td className="px-3 py-3 text-right tabular-nums">{row.excused}</td>
                        <td className="px-3 py-3 text-right tabular-nums">{row.sick}</td>
                        <td className="px-3 py-3 text-right tabular-nums">{row.absent}</td>
                        <td className="px-4 py-3 text-right font-bold tabular-nums">
                          {row.rate === null ? t("grade.none") : `${formatNumber(row.rate, 0)}%`}
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            </Card>
          )
        }
      </QueryView>
    </div>
  );
}
