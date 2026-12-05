import { t } from "../../../shared/lib/i18n";
import { EmptyState, QueryView } from "../../../shared/ui/feedback";
import { Badge, Card } from "../../../shared/ui/surface";
import { useAtRiskReport } from "../api/reports";

const reasonLabel = {
  absent_streak: "homeroom.reason_absent",
  overdue_assignments: "homeroom.reason_overdue",
  low_grades: "homeroom.reason_low",
} as const;

export function RiskReport({ classId }: { classId: string }) {
  const report = useAtRiskReport(classId);
  return (
    <QueryView query={report}>
      {(data) => {
        const students = data.classes.flatMap((item) => item.students);
        if (students.length === 0) {
          return <EmptyState icon="check" title={t("homeroom.no_risk")} />;
        }
        const grouped = data.classes.length > 1;
        return (
          <div className="flex flex-col gap-3">
            <p className="text-sm text-muted">
              {t("homeroom.risk_hint", {
                absent: data.thresholds.absent_streak,
                pending: data.thresholds.pending_assignments,
                grade: data.thresholds.passing_grade,
              })}
            </p>
            {data.classes
              .filter((item) => item.students.length > 0)
              .map((item) => (
                <section key={item.class_id} className="flex flex-col gap-3">
                  {grouped && (
                    <h3 className="text-[17px] font-extrabold text-brand-text">{item.class_name}</h3>
                  )}
                  {item.students.map((student) => (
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
                </section>
              ))}
          </div>
        );
      }}
    </QueryView>
  );
}
