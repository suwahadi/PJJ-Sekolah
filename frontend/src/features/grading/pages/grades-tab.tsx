import { useState } from "react";

import type { GradeRecap } from "../../../shared/api/types";
import { formatDateTime } from "../../../shared/lib/format";
import { t } from "../../../shared/lib/i18n";
import { Button, buttonClass } from "../../../shared/ui/button";
import { Icon } from "../../../shared/ui/icon";
import { EmptyState, QueryView } from "../../../shared/ui/feedback";
import { Card } from "../../../shared/ui/surface";
import { useClassroomContext } from "../../classroom/components/classroom-context";
import { gradeExportUrl, useClassroomGrades } from "../api/grades";
import { GradeBreakdown } from "../components/grade-breakdown";
import { GradebookTable } from "../components/gradebook-table";
import { WeightsDialog } from "../components/weights-dialog";

function TeacherGrades({ classroomId, recap }: { classroomId: string; recap: GradeRecap }) {
  const [editing, setEditing] = useState(false);
  return (
    <div className="flex flex-col gap-4">
      <Card className="flex flex-wrap items-center gap-3 p-4">
        <div className="min-w-0 flex-1 text-[15px]">
          <p className="font-bold">
            {t("grade.weights_summary", {
              assignment: recap.weights.assignment,
              quiz: recap.weights.quiz,
              attendance: recap.weights.attendance,
            })}
          </p>
          <p className="text-sm text-muted">
            {recap.locked_at
              ? t("grade.locked_at", { date: formatDateTime(recap.locked_at) })
              : t("grade.computed_at", { date: formatDateTime(recap.computed_at) })}
          </p>
        </div>
        <Button
          size="sm"
          icon="settings"
          onClick={() => setEditing(true)}
          disabled={Boolean(recap.locked_at)}
        >
          {t("grade.weights_title")}
        </Button>
        <a href={gradeExportUrl(classroomId, "xlsx")} className={buttonClass("secondary", "sm")} download>
          <Icon name="download" />
          {t("grade.export_xlsx")}
        </a>
        <a href={gradeExportUrl(classroomId, "pdf")} className={buttonClass("secondary", "sm")} download>
          <Icon name="download" />
          {t("grade.export_pdf")}
        </a>
      </Card>
      <GradebookTable recap={recap} />
      {editing && (
        <WeightsDialog classroomId={classroomId} weights={recap.weights} onClose={() => setEditing(false)} />
      )}
    </div>
  );
}

export default function GradesTab() {
  const { classroom } = useClassroomContext();
  const grades = useClassroomGrades(classroom.id);
  return (
    <QueryView query={grades}>
      {(recap) => {
        if (classroom.can_manage) {
          return <TeacherGrades classroomId={classroom.id} recap={recap} />;
        }
        const row = recap.students[0];
        if (!row) {
          return <EmptyState icon="award" title={t("grade.empty")} />;
        }
        return (
          <Card className="max-w-2xl p-5 md:p-7">
            <GradeBreakdown recap={recap} row={row} />
            <p className="mt-5 text-sm leading-relaxed text-muted">{t("grade.explainer")}</p>
          </Card>
        );
      }}
    </QueryView>
  );
}
