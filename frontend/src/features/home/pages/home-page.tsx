import { Suspense, lazy } from "react";

import { t } from "../../../shared/lib/i18n";
import { useLogout, useMe } from "../../auth/api/auth";
import StudentHome from "./student-home";

const TeacherHome = lazy(() => import("./teacher-home"));
const AdminHome = lazy(() => import("./admin-home"));

export default function HomePage() {
  const me = useMe();
  const logout = useLogout();
  const user = me.data?.user;
  if (!user) {
    return null;
  }
  return (
    <main>
      <h1>{t("home.greeting", { name: user.full_name })}</h1>
      <Suspense fallback={<p role="status">{t("app.loading")}</p>}>
        {user.role === "student" && <StudentHome />}
        {user.role === "teacher" && <TeacherHome />}
        {user.role === "admin" && <AdminHome />}
      </Suspense>
      <button type="button" onClick={() => logout.mutate()}>
        {t("auth.logout")}
      </button>
    </main>
  );
}
