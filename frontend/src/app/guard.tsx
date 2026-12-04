import type { ReactNode } from "react";
import { Navigate, useLocation } from "react-router";

import { useMe } from "../features/auth/api/auth";
import type { Role } from "../shared/api/types";
import { errorMessage } from "../shared/lib/errors";
import { t } from "../shared/lib/i18n";

export function RequireAuth({ children, roles }: { children: ReactNode; roles?: Role[] }) {
  const me = useMe();
  const location = useLocation();
  if (me.isPending) {
    return <p role="status">{t("app.loading")}</p>;
  }
  if (me.isError) {
    return <p role="alert">{errorMessage(me.error)}</p>;
  }
  if (!me.data) {
    return <Navigate to="/login" replace state={{ from: location.pathname }} />;
  }
  if (me.data.user.must_change_password && location.pathname !== "/change-password") {
    return <Navigate to="/change-password" replace />;
  }
  if (roles && !roles.includes(me.data.user.role)) {
    return <Navigate to="/" replace />;
  }
  return children;
}
