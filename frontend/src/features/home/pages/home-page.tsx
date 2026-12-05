import { lazy } from "react";

import { withAdminMessages } from "../../../shared/lib/i18n";
import { useMe } from "../../auth/api/auth";
import StudentHome from "./student-home";

const TeacherHome = lazy(() => import("./teacher-home"));
const AdminHome = lazy(withAdminMessages(() => import("./admin-home")));

export default function HomePage() {
  const me = useMe();
  const user = me.data?.user;
  if (!user) {
    return null;
  }
  if (user.role === "teacher") {
    return <TeacherHome />;
  }
  if (user.role === "admin") {
    return <AdminHome />;
  }
  return <StudentHome />;
}
