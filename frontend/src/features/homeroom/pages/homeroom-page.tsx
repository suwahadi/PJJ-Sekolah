import { type FormEvent, useState } from "react";

import type { Account } from "../../../shared/api/types";
import { errorMessage } from "../../../shared/lib/errors";
import { currentMonth, formatDateTime, formatNumber } from "../../../shared/lib/format";
import { t } from "../../../shared/lib/i18n";
import { serverNow } from "../../../shared/lib/server-clock";
import { Button, buttonClass } from "../../../shared/ui/button";
import { EmptyState, Loading, QueryView } from "../../../shared/ui/feedback";
import { TextField } from "../../../shared/ui/field";
import { Icon } from "../../../shared/ui/icon";
import { ConfirmDialog, Dialog, PageHeader, Segmented } from "../../../shared/ui/layout";
import { Alert, Badge, Card } from "../../../shared/ui/surface";
import { useMe } from "../../auth/api/auth";
import { reportExportUrl, useAtRiskReport, useAttendanceReport } from "../../report/api/reports";
import { ledgerExportUrl, useHomeroomStudents, useLedger, useResetStudentPassword } from "../api/homeroom";

type Section = "students" | "ledger" | "attendance" | "risk";

function Students() {
  const [search, setSearch] = useState("");
  const [applied, setApplied] = useState("");
  const students = useHomeroomStudents(applied);
  const reset = useResetStudentPassword();
  const [target, setTarget] = useState<Account | null>(null);
  const [temporary, setTemporary] = useState<{ name: string; password: string } | null>(null);
  const items = students.data?.pages.flatMap((page) => page.data) ?? [];
  const submit = (event: FormEvent) => {
    event.preventDefault();
    setApplied(search.trim());
  };
  return (
    <div className="flex flex-col gap-4">
      <div className="flex flex-wrap items-end gap-3">
        <form onSubmit={submit} className="flex flex-1 items-end gap-2">
          <TextField
            type="search"
            label={t("homeroom.search")}
            value={search}
            onChange={(event) => setSearch(event.target.value)}
            wrapperClassName="flex-1 max-w-md"
          />
          <Button type="submit" icon="search">
            {t("question.apply")}
          </Button>
        </form>
        <a href={reportExportUrl("login-cards", {})} className={buttonClass("secondary", "md")} download>
          <Icon name="printer" />
          {t("homeroom.login_cards")}
        </a>
      </div>
      {students.isPending ? (
        <Loading />
      ) : (
        <Card className="p-2">
          <ul className="flex flex-col divide-y divide-line">
            {items.map((student) => (
              <li key={student.id} className="flex flex-wrap items-center gap-3 px-3 py-3">
                <div className="min-w-0 flex-1">
                  <p className="font-semibold">{student.full_name}</p>
                  <p className="text-sm text-muted">
                    {student.nisn ?? ""}
                    {student.last_login_at
                      ? ` · ${t("member.last_login", { time: formatDateTime(student.last_login_at) })}`
                      : ` · ${t("member.never_login")}`}
                  </p>
                </div>
                {student.must_change_password && <Badge tone="warn">{t("homeroom.initial_password")}</Badge>}
                {!student.is_active && <Badge tone="neutral">{t("homeroom.inactive")}</Badge>}
                <Button size="sm" icon="key" onClick={() => setTarget(student)}>
                  {t("homeroom.reset_password")}
                </Button>
              </li>
            ))}
          </ul>
          {students.hasNextPage && (
            <div className="flex justify-center p-3">
              <Button onClick={() => void students.fetchNextPage()} disabled={students.isFetchingNextPage}>
                {t("ui.load_more")}
              </Button>
            </div>
          )}
        </Card>
      )}
      <ConfirmDialog
        open={target !== null}
        title={t("homeroom.reset_password")}
        message={
          reset.isError
            ? errorMessage(reset.error)
            : t("homeroom.reset_confirm", { name: target?.full_name ?? "" })
        }
        confirmLabel={t("homeroom.reset_password")}
        pending={reset.isPending}
        onConfirm={() =>
          target &&
          reset.mutate(target.id, {
            onSuccess: (result) => {
              setTemporary({ name: target.full_name, password: result.temporary_password });
              setTarget(null);
            },
          })
        }
        onClose={() => setTarget(null)}
      />
      <Dialog
        open={temporary !== null}
        title={t("homeroom.temporary_title")}
        onClose={() => setTemporary(null)}
      >
        <div className="flex flex-col gap-3">
          <p className="text-[15px]">{t("homeroom.temporary_body", { name: temporary?.name ?? "" })}</p>
          <p className="rounded-xl bg-accent-soft px-4 py-3 text-center font-mono text-2xl font-bold tracking-widest">
            {temporary?.password}
          </p>
        </div>
      </Dialog>
    </div>
  );
}

function LedgerView({ classId }: { classId: string }) {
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

function AttendanceView({ classId }: { classId: string }) {
  const [month, setMonth] = useState(() => currentMonth(serverNow()));
  const report = useAttendanceReport({ class_id: classId }, month);
  const params = (format: string) => ({ class_id: classId, month, format });
  return (
    <div className="flex flex-col gap-3">
      <div className="flex flex-wrap items-end gap-3">
        <TextField
          type="month"
          label={t("attendance.month")}
          value={month}
          onChange={(event) => event.target.value && setMonth(event.target.value)}
          wrapperClassName="w-48"
        />
        <div className="ml-auto flex gap-2">
          <a
            href={reportExportUrl("attendance-monthly", params("xlsx"))}
            className={buttonClass("secondary", "sm")}
            download
          >
            <Icon name="download" />
            {t("grade.export_xlsx")}
          </a>
          <a
            href={reportExportUrl("attendance-monthly", params("pdf"))}
            className={buttonClass("secondary", "sm")}
            download
          >
            <Icon name="download" />
            {t("grade.export_pdf")}
          </a>
        </div>
      </div>
      <QueryView query={report}>
        {(data) => (
          <Card className="p-2">
            <p className="px-3 py-2 text-sm font-semibold text-muted">
              {t("attendance.sessions_count", { count: data.sessions })}
            </p>
            <ul className="flex flex-col divide-y divide-line">
              {data.students.map((row) => (
                <li key={row.student_id} className="flex flex-wrap items-center gap-3 px-3 py-3">
                  <span className="min-w-0 flex-1 font-semibold">{row.full_name}</span>
                  <span className="text-sm text-muted tabular-nums">
                    {t("attendance.counts", {
                      present: row.present,
                      excused: row.excused,
                      sick: row.sick,
                      absent: row.absent,
                    })}
                  </span>
                  <span className="w-14 text-right font-bold tabular-nums">
                    {row.rate === null ? t("grade.none") : `${formatNumber(row.rate, 0)}%`}
                  </span>
                </li>
              ))}
            </ul>
          </Card>
        )}
      </QueryView>
    </div>
  );
}

const reasonLabel = {
  absent_streak: "homeroom.reason_absent",
  overdue_assignments: "homeroom.reason_overdue",
  low_grades: "homeroom.reason_low",
} as const;

function RiskView({ classId }: { classId: string }) {
  const report = useAtRiskReport(classId);
  return (
    <QueryView query={report}>
      {(data) => {
        const students = data.classes.flatMap((item) => item.students);
        if (students.length === 0) {
          return <EmptyState icon="check" title={t("homeroom.no_risk")} />;
        }
        return (
          <div className="flex flex-col gap-3">
            <p className="text-sm text-muted">
              {t("homeroom.risk_hint", {
                absent: data.thresholds.absent_streak,
                pending: data.thresholds.pending_assignments,
                grade: data.thresholds.passing_grade,
              })}
            </p>
            {students.map((student) => (
              <Card key={student.student_id} className="flex flex-col gap-2 p-4">
                <p className="font-bold">{student.full_name}</p>
                <div className="flex flex-wrap gap-1.5">
                  {student.reasons.map((reason) => (
                    <Badge key={reason} tone="danger">
                      {t(reasonLabel[reason])}
                    </Badge>
                  ))}
                </div>
                <p className="text-sm text-muted">
                  {t("homeroom.risk_detail", {
                    absent: student.absent_streak,
                    overdue: student.overdue_assignments,
                  })}
                  {student.low_subjects.length > 0 ? ` · ${student.low_subjects.join(", ")}` : ""}
                </p>
              </Card>
            ))}
          </div>
        );
      }}
    </QueryView>
  );
}

export default function HomeroomPage() {
  const me = useMe();
  const classId = me.data?.user.homeroom_class_id;
  const [section, setSection] = useState<Section>("students");
  if (!classId) {
    return <Alert tone="info">{t("homeroom.not_homeroom")}</Alert>;
  }
  const sections: { id: Section; label: string }[] = [
    { id: "students", label: t("homeroom.students") },
    { id: "ledger", label: t("homeroom.ledger") },
    { id: "attendance", label: t("attendance.title") },
    { id: "risk", label: t("homeroom.at_risk") },
  ];
  return (
    <div className="flex flex-col gap-6">
      <PageHeader title={t("nav.homeroom")} description={t("homeroom.page_intro")} />
      <Segmented items={sections} value={section} onChange={setSection} label={t("nav.homeroom")} />
      <div role="tabpanel">
        {section === "students" && <Students />}
        {section === "ledger" && <LedgerView classId={classId} />}
        {section === "attendance" && <AttendanceView classId={classId} />}
        {section === "risk" && <RiskView classId={classId} />}
      </div>
    </div>
  );
}
