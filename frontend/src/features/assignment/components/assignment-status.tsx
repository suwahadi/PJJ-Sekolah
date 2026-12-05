import type { Assignment } from "../../../shared/api/types";
import { formatNumber } from "../../../shared/lib/format";
import { t } from "../../../shared/lib/i18n";
import { serverNow } from "../../../shared/lib/server-clock";
import { Badge } from "../../../shared/ui/surface";

export function isPastDue(assignment: Pick<Assignment, "due_at">): boolean {
  return Date.parse(assignment.due_at) <= serverNow();
}

export function StudentAssignmentStatus({ assignment }: { assignment: Assignment }) {
  const mine = assignment.my_submission;
  if (mine && mine.score !== null) {
    return <Badge tone="ok">{t("assignment.score", { score: formatNumber(mine.score, 1) })}</Badge>;
  }
  if (mine) {
    return (
      <Badge tone="info">{mine.is_late ? t("assignment.submitted_late") : t("assignment.submitted")}</Badge>
    );
  }
  if (isPastDue(assignment)) {
    return <Badge tone="danger">{t("assignment.missing")}</Badge>;
  }
  return <Badge tone="warn">{t("assignment.not_submitted")}</Badge>;
}
