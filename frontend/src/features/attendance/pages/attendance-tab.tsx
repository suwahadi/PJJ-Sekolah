import { useClassroomContext } from "../../classroom/components/classroom-context";
import { AttendanceReport } from "../../report/components/attendance-report";

export default function AttendanceTab() {
  const { classroom } = useClassroomContext();
  return <AttendanceReport scope={{ classroom_id: classroom.id }} />;
}
