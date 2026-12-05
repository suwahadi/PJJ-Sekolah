import { Link } from "react-router";

import type { Classroom } from "../../../shared/api/types";
import { t } from "../../../shared/lib/i18n";
import { EmptyState, QueryView } from "../../../shared/ui/feedback";
import { Icon } from "../../../shared/ui/icon";
import { PageHeader } from "../../../shared/ui/layout";
import { Card } from "../../../shared/ui/surface";
import { useMe } from "../../auth/api/auth";
import { useClassrooms } from "../api/classrooms";

function ClassroomCard({ classroom, showTeacher }: { classroom: Classroom; showTeacher: boolean }) {
  return (
    <Link to={`/classrooms/${classroom.id}`} className="group block rounded-2xl focus-visible:outline-3">
      <Card className="flex h-full flex-col gap-3 p-5 transition-colors group-hover:border-line-strong">
        <div className="flex items-start justify-between gap-3">
          <span className="grid size-11 place-items-center rounded-xl bg-brand-soft text-brand-text">
            <Icon name="book" />
          </span>
          <span className="rounded-full bg-neutral-bg px-3 py-1 text-[13px] font-bold text-neutral">
            {classroom.class_name}
          </span>
        </div>
        <div>
          <h2 className="text-lg font-extrabold">{classroom.subject_name}</h2>
          <p className="mt-1 text-[15px] text-muted">
            {showTeacher
              ? classroom.teacher_name
              : t("classroom.subject_code", { code: classroom.subject_code })}
          </p>
        </div>
      </Card>
    </Link>
  );
}

export default function ClassroomListPage() {
  const classrooms = useClassrooms();
  const me = useMe();
  const isStudent = me.data?.user.role === "student";
  return (
    <div className="flex flex-col gap-6">
      <PageHeader title={t("nav.classrooms")} />
      <QueryView query={classrooms}>
        {(items) =>
          items.length === 0 ? (
            <EmptyState icon="book" title={t("classroom.empty_title")}>
              {t("classroom.empty_body")}
            </EmptyState>
          ) : (
            <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-3">
              {[...items]
                .sort(
                  (a, b) =>
                    a.subject_name.localeCompare(b.subject_name, "id") ||
                    a.class_name.localeCompare(b.class_name, "id"),
                )
                .map((classroom) => (
                  <ClassroomCard key={classroom.id} classroom={classroom} showTeacher={isStudent} />
                ))}
            </div>
          )
        }
      </QueryView>
    </div>
  );
}
