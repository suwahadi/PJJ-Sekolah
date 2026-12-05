import { t } from "../../../shared/lib/i18n";
import { EmptyState, QueryView } from "../../../shared/ui/feedback";
import { Card } from "../../../shared/ui/surface";
import { useClassroomContext } from "../../classroom/components/classroom-context";
import { useClassroomGrades } from "../api/grades";
import { GradeBreakdown } from "../components/grade-breakdown";
import { GradebookTable } from "../components/gradebook-table";

export default function GradesTab() {
  const { classroom } = useClassroomContext();
  const grades = useClassroomGrades(classroom.id);
  return (
    <QueryView query={grades}>
      {(recap) => {
        if (classroom.can_manage) {
          return <GradebookTable recap={recap} />;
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
