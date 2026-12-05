import type { Assignment } from "../../../shared/api/types";
import { t } from "../../../shared/lib/i18n";
import { PublishBadge } from "../../../shared/ui/publish-badge";
import { Card, CardTitle } from "../../../shared/ui/surface";

export function AssignmentTeacherView({ assignment }: { assignment: Assignment }) {
  return (
    <Card className="flex flex-col gap-3 p-5">
      <CardTitle
        icon="users"
        action={<PublishBadge state={assignment.state} publishAt={assignment.publish_at} />}
      >
        {t("assignment.submissions_count", { count: assignment.submission_count ?? 0 })}
      </CardTitle>
    </Card>
  );
}
