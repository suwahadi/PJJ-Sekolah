import { ActivityReportView } from "../../report/components/activity-report";
import { useClassroomContext } from "../components/classroom-context";

export default function MembersTab() {
  const { classroom } = useClassroomContext();
  return <ActivityReportView scope={{ classroom_id: classroom.id }} />;
}
