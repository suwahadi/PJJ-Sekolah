import { Outlet, useParams } from "react-router";

import { t } from "../../../shared/lib/i18n";
import { QueryView } from "../../../shared/ui/feedback";
import { Chip, PageHeader, type TabItem, TabNav } from "../../../shared/ui/layout";
import { Card } from "../../../shared/ui/surface";
import { useClassroom } from "../api/classrooms";
import type { ClassroomContext } from "../components/classroom-context";

export default function ClassroomLayout() {
  const { classroomId = "" } = useParams();
  const classroom = useClassroom(classroomId);
  return (
    <QueryView query={classroom}>
      {(data) => {
        const base = `/classrooms/${data.id}`;
        const tabs: TabItem[] = [
          { to: base, label: t("classroom.tab_meetings"), icon: "book", end: true },
          { to: `${base}/assignments`, label: t("classroom.tab_assignments"), icon: "clipboard" },
          { to: `${base}/quizzes`, label: t("classroom.tab_quizzes"), icon: "quiz" },
          { to: `${base}/grades`, label: t("classroom.tab_grades"), icon: "award" },
          { to: `${base}/discussions`, label: t("classroom.tab_discussions"), icon: "chat" },
          ...(data.can_manage
            ? [
                {
                  to: `${base}/attendance`,
                  label: t("classroom.tab_attendance"),
                  icon: "attendance" as const,
                },
                { to: `${base}/members`, label: t("classroom.tab_members"), icon: "users" as const },
                { to: `${base}/settings`, label: t("classroom.tab_settings"), icon: "settings" as const },
              ]
            : []),
        ];
        const context: ClassroomContext = { classroom: data };
        return (
          <div className="flex flex-col gap-6">
            <Card className="overflow-hidden">
              <div className="px-5 pt-5 pb-4 md:px-7 md:pt-6">
                <PageHeader
                  crumbs={[{ label: t("nav.classrooms"), to: "/classrooms" }, { label: data.class_name }]}
                  title={data.subject_name}
                  meta={
                    <>
                      <Chip icon="users">{data.class_name}</Chip>
                      <Chip icon="user">{data.teacher_name}</Chip>
                    </>
                  }
                />
              </div>
              <div className="border-t border-line bg-subtle px-5 md:px-7">
                <TabNav items={tabs} label={t("classroom.tabs_label")} />
              </div>
            </Card>
            <Outlet context={context} />
          </div>
        );
      }}
    </QueryView>
  );
}
