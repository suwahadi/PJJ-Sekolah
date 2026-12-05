import { useState } from "react";

import type { Account } from "../../../shared/api/types";
import { formatDateTime } from "../../../shared/lib/format";
import { t } from "../../../shared/lib/i18n";
import { Button, buttonClass } from "../../../shared/ui/button";
import { Loading } from "../../../shared/ui/feedback";
import { FilterBar } from "../../../shared/ui/filter-bar";
import { TextField } from "../../../shared/ui/field";
import { Icon } from "../../../shared/ui/icon";
import { PageHeader, Segmented } from "../../../shared/ui/layout";
import { Alert, Badge, Card } from "../../../shared/ui/surface";
import { useMe } from "../../auth/api/auth";
import { reportExportUrl } from "../../report/api/reports";
import { AttendanceReport } from "../../report/components/attendance-report";
import { LedgerView } from "../../report/components/ledger-view";
import { RiskReport } from "../../report/components/risk-report";
import { ResetPasswordFlow } from "../../user/components/password-dialogs";
import { useHomeroomStudents, useResetStudentPassword } from "../api/homeroom";

type Section = "students" | "ledger" | "attendance" | "risk";

function Students() {
  const [search, setSearch] = useState("");
  const [applied, setApplied] = useState("");
  const students = useHomeroomStudents(applied);
  const reset = useResetStudentPassword();
  const [target, setTarget] = useState<Account | null>(null);
  const items = students.data?.pages.flatMap((page) => page.data) ?? [];
  return (
    <div className="flex flex-col gap-4">
      <FilterBar
        onSubmit={() => setApplied(search.trim())}
        search={
          <TextField
            type="search"
            hideLabel
            label={t("homeroom.search")}
            placeholder={t("homeroom.search")}
            value={search}
            onChange={(event) => setSearch(event.target.value)}
          />
        }
      />
      <a
        href={reportExportUrl("login-cards", {})}
        className={buttonClass("secondary", "md", "self-start")}
        download
      >
        <Icon name="printer" />
        {t("homeroom.login_cards")}
      </a>
      {students.isPending ? (
        <Loading />
      ) : (
        <Card className="p-2">
          <ul className="flex flex-col divide-y divide-line">
            {items.map((student) => (
              <li key={student.id} className="flex items-center gap-3 px-3 py-3">
                <div className="min-w-0 flex-1">
                  <p className="truncate font-semibold">{student.full_name}</p>
                  <p className="truncate text-sm text-muted">
                    {student.nisn ?? ""}
                    {student.last_login_at
                      ? ` · ${t("member.last_login", { time: formatDateTime(student.last_login_at) })}`
                      : ` · ${t("member.never_login")}`}
                  </p>
                  {(student.must_change_password || !student.is_active) && (
                    <div className="mt-1.5 flex flex-wrap gap-1.5">
                      {student.must_change_password && (
                        <Badge tone="warn">{t("homeroom.initial_password")}</Badge>
                      )}
                      {!student.is_active && <Badge tone="neutral">{t("homeroom.inactive")}</Badge>}
                    </div>
                  )}
                </div>
                <Button
                  size="sm"
                  icon="key"
                  className="size-11 shrink-0 px-0 sm:w-auto sm:px-4"
                  aria-label={t("homeroom.reset_password")}
                  onClick={() => setTarget(student)}
                >
                  <span className="hidden sm:inline">{t("homeroom.reset_password")}</span>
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
      <ResetPasswordFlow target={target} onClose={() => setTarget(null)} reset={reset} />
    </div>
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
        {section === "attendance" && <AttendanceReport scope={{ class_id: classId }} />}
        {section === "risk" && <RiskReport classId={classId} />}
      </div>
    </div>
  );
}
