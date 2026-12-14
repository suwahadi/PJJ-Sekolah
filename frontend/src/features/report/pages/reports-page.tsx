import { useState } from "react";

import { t } from "../../../shared/lib/i18n";
import { buttonClass } from "../../../shared/ui/button";
import { EmptyState, Loading } from "../../../shared/ui/feedback";
import { SelectField } from "../../../shared/ui/field";
import { Icon } from "../../../shared/ui/icon";
import { PageHeader, Segmented } from "../../../shared/ui/layout";
import { Card } from "../../../shared/ui/surface";
import { useAdminClasses } from "../../academic/api/academic";
import { reportExportUrl } from "../api/reports";
import { ActivityReportView } from "../components/activity-report";
import { AttendanceReport } from "../components/attendance-report";
import { LedgerView } from "../components/ledger-view";
import { RiskReport } from "../components/risk-report";

type Section = "attendance" | "activity" | "ledger" | "risk";

export default function ReportsPage() {
  const classes = useAdminClasses();
  const sorted = [...(classes.data ?? [])].sort(
    (a, b) => a.grade_level - b.grade_level || a.name.localeCompare(b.name, "id"),
  );
  const [chosen, setChosen] = useState("");
  const classId = chosen || sorted[0]?.id || "";
  const [section, setSection] = useState<Section>("attendance");
  const sections: { id: Section; label: string }[] = [
    { id: "attendance", label: t("attendance.title") },
    { id: "activity", label: t("report.activity") },
    { id: "ledger", label: t("homeroom.ledger") },
    { id: "risk", label: t("homeroom.at_risk") },
  ];

  return (
    <div className="flex flex-col gap-6">
      <PageHeader title={t("nav.reports")} description={t("report.page_intro")} />
      {classes.isPending ? (
        <Loading />
      ) : sorted.length === 0 ? (
        <EmptyState icon="chart" title={t("academic.no_classes")} />
      ) : (
        <>
          <Card className="flex flex-wrap items-end gap-3 p-4">
            <SelectField
              label={t("teaching.class")}
              value={section === "risk" ? chosen : classId}
              onChange={(event) => setChosen(event.target.value)}
              wrapperClassName="w-full sm:w-60"
            >
              {section === "risk" && <option value="">{t("teaching.all_classes")}</option>}
              {sorted.map((option) => (
                <option key={option.id} value={option.id}>
                  {option.name}
                </option>
              ))}
            </SelectField>
            {classId && (
              <a
                href={reportExportUrl("login-cards", { class_id: classId })}
                className={buttonClass("secondary", "md", "w-full sm:ml-auto sm:w-auto")}
                download
              >
                <Icon name="printer" />
                {t("homeroom.login_cards")}
              </a>
            )}
          </Card>
          <Segmented items={sections} value={section} onChange={setSection} label={t("nav.reports")} />
          <div role="tabpanel">
            {section === "attendance" && <AttendanceReport key={classId} scope={{ class_id: classId }} />}
            {section === "activity" && <ActivityReportView scope={{ class_id: classId }} />}
            {section === "ledger" && <LedgerView classId={classId} />}
            {section === "risk" && <RiskReport classId={chosen} />}
          </div>
        </>
      )}
    </div>
  );
}
