import { Link } from "react-router";

import { formatNumber } from "../../../shared/lib/format";
import { t } from "../../../shared/lib/i18n";
import { EmptyState, Loading, QueryView } from "../../../shared/ui/feedback";
import { PageHeader } from "../../../shared/ui/layout";
import { Badge, Card } from "../../../shared/ui/surface";
import { useClassrooms } from "../../classroom/api/classrooms";
import { useGradesFor } from "../api/grades";
import { hasGrades } from "../lib/graded";
import type { Classroom } from "../../../shared/api/types";

function GradeList({ classrooms }: { classrooms: Classroom[] }) {
  const results = useGradesFor(classrooms);
  return (
    <ul className="flex flex-col gap-3">
      {classrooms.map((classroom, index) => {
        const result = results[index];
        const row = result?.data?.students[0];
        return (
          <li key={classroom.id}>
            <Link to={`/classrooms/${classroom.id}/grades`} className="group block rounded-2xl">
              <Card className="flex items-center gap-4 px-4 py-4 transition-colors group-hover:border-line-strong md:px-5">
                <div className="min-w-0 flex-1">
                  <p className="text-[17px] font-bold text-brand-text">{classroom.subject_name}</p>
                  <p className="text-sm text-muted">{classroom.teacher_name}</p>
                </div>
                {result?.isPending ? (
                  <span className="text-sm text-muted">{t("app.loading")}</span>
                ) : row && hasGrades(row) ? (
                  <div className="flex shrink-0 flex-col items-end gap-1">
                    <span className="text-2xl leading-none font-extrabold text-brand-text">
                      {formatNumber(row.final_score, 0)}
                    </span>
                    <Badge tone={row.passed ? "ok" : "danger"}>
                      {row.passed ? t("grade.pass_short") : t("grade.fail_short")}
                    </Badge>
                  </div>
                ) : (
                  <span className="text-sm text-muted">{t("grade.none")}</span>
                )}
              </Card>
            </Link>
          </li>
        );
      })}
    </ul>
  );
}

export default function MyGradesPage() {
  const classrooms = useClassrooms();
  return (
    <div className="flex flex-col gap-6">
      <PageHeader title={t("nav.grades")} description={t("grade.page_intro")} />
      <QueryView query={classrooms} loading={<Loading />}>
        {(items) =>
          items.length === 0 ? (
            <EmptyState icon="award" title={t("grade.empty")} />
          ) : (
            <GradeList
              classrooms={[...items].sort((a, b) => a.subject_name.localeCompare(b.subject_name, "id"))}
            />
          )
        }
      </QueryView>
    </div>
  );
}
