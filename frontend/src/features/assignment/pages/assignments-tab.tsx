import { Link } from "react-router";

import type { Assignment } from "../../../shared/api/types";
import { formatDateTime } from "../../../shared/lib/format";
import { t } from "../../../shared/lib/i18n";
import { EmptyState, QueryView } from "../../../shared/ui/feedback";
import { Icon } from "../../../shared/ui/icon";
import { PublishBadge } from "../../../shared/ui/publish-badge";
import { Card } from "../../../shared/ui/surface";
import { useClassroomContext } from "../../classroom/components/classroom-context";
import { useAssignments } from "../api/assignments";
import { StudentAssignmentStatus, isPastDue } from "../components/assignment-status";
import { CreateBar } from "../../classroom/components/create-bar";

function orderAssignments(items: Assignment[]): Assignment[] {
  const open = items.filter((item) => !isPastDue(item)).sort((a, b) => a.due_at.localeCompare(b.due_at));
  const closed = items.filter((item) => isPastDue(item)).sort((a, b) => b.due_at.localeCompare(a.due_at));
  return [...open, ...closed];
}

function AssignmentRow({ assignment, manage }: { assignment: Assignment; manage: boolean }) {
  return (
    <Link to={`/assignments/${assignment.id}`} className="group block rounded-2xl">
      <Card className="flex items-start gap-4 px-4 py-4 transition-colors group-hover:border-line-strong sm:items-center md:px-5">
        <span className="grid size-11 shrink-0 place-items-center rounded-xl bg-brand-soft text-brand-text">
          <Icon name="clipboard" />
        </span>
        <div className="min-w-0 flex-1">
          <p className="text-[17px] leading-snug font-bold text-brand-text">{assignment.title}</p>
          <p className="mt-1 text-sm text-muted">
            {t("assignment.due", { date: formatDateTime(assignment.due_at) })}
            {manage
              ? ` · ${t("assignment.submissions_count", { count: assignment.submission_count ?? 0 })}`
              : ""}
          </p>
          <div className="mt-2 sm:hidden">
            {manage ? (
              <PublishBadge state={assignment.state} publishAt={assignment.publish_at} />
            ) : (
              <StudentAssignmentStatus assignment={assignment} />
            )}
          </div>
        </div>
        <div className="hidden shrink-0 sm:block">
          {manage ? (
            <PublishBadge state={assignment.state} publishAt={assignment.publish_at} />
          ) : (
            <StudentAssignmentStatus assignment={assignment} />
          )}
        </div>
      </Card>
    </Link>
  );
}

export default function AssignmentsTab() {
  const { classroom } = useClassroomContext();
  const assignments = useAssignments(classroom.id);
  return (
    <section aria-label={t("classroom.tab_assignments")} className="flex flex-col gap-3">
      {classroom.can_manage && (
        <CreateBar to={`/classrooms/${classroom.id}/assignments/new`} label={t("assignment.create_title")} />
      )}
      <QueryView query={assignments}>
        {(items) =>
          items.length === 0 ? (
            <EmptyState icon="clipboard" title={t("assignment.empty_title")} />
          ) : (
            orderAssignments(items).map((assignment) => (
              <AssignmentRow key={assignment.id} assignment={assignment} manage={classroom.can_manage} />
            ))
          )
        }
      </QueryView>
    </section>
  );
}
