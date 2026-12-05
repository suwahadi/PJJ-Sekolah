import { formatDateTime } from "../../../shared/lib/format";
import { t } from "../../../shared/lib/i18n";
import { QueryView } from "../../../shared/ui/feedback";
import { Avatar, Card, Stat } from "../../../shared/ui/surface";
import { useActivityReport } from "../../report/api/reports";
import { useClassroomContext } from "../components/classroom-context";

export default function MembersTab() {
  const { classroom } = useClassroomContext();
  const report = useActivityReport({ classroom_id: classroom.id });
  return (
    <QueryView query={report}>
      {(data) => (
        <div className="flex flex-col gap-4">
          <div className="grid grid-cols-3 gap-3">
            <Stat label={t("member.total_materials")} value={data.totals.materials} />
            <Stat label={t("member.total_assignments")} value={data.totals.assignments} />
            <Stat label={t("member.total_quizzes")} value={data.totals.quizzes} />
          </div>
          <Card className="flex flex-col p-2 md:p-3">
            <ul className="flex flex-col divide-y divide-line">
              {data.students.map((student) => (
                <li key={student.student_id} className="flex flex-wrap items-center gap-3 px-2 py-3">
                  <Avatar name={student.full_name} className="size-10" />
                  <div className="min-w-0 flex-1">
                    <p className="font-semibold">{student.full_name}</p>
                    <p className="text-sm text-muted">
                      {student.nisn ? `${student.nisn} · ` : ""}
                      {student.last_login_at
                        ? t("member.last_login", { time: formatDateTime(student.last_login_at) })
                        : t("member.never_login")}
                    </p>
                  </div>
                  <dl className="flex gap-4 text-center text-sm">
                    <div>
                      <dt className="text-muted">{t("member.materials")}</dt>
                      <dd className="font-bold tabular-nums">
                        {student.materials_opened}/{data.totals.materials}
                      </dd>
                    </div>
                    <div>
                      <dt className="text-muted">{t("member.assignments")}</dt>
                      <dd className="font-bold tabular-nums">
                        {student.assignments_submitted}/{data.totals.assignments}
                      </dd>
                    </div>
                    <div>
                      <dt className="text-muted">{t("member.quizzes")}</dt>
                      <dd className="font-bold tabular-nums">
                        {student.quizzes_taken}/{data.totals.quizzes}
                      </dd>
                    </div>
                  </dl>
                </li>
              ))}
            </ul>
          </Card>
        </div>
      )}
    </QueryView>
  );
}
