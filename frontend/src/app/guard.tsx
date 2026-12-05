import type { ReactNode } from "react";
import { Navigate, useLocation } from "react-router";

import { useMe } from "../features/auth/api/auth";
import type { Role } from "../shared/api/types";
import { ErrorState, Loading } from "../shared/ui/feedback";

export function RequireAuth({ children, roles }: { children: ReactNode; roles?: Role[] }) {
  const me = useMe();
  const location = useLocation();
  if (me.isPending) {
    return (
      <div className="grid min-h-dvh place-items-center">
        <Loading />
      </div>
    );
  }
  if (me.isError) {
    return (
      <div className="mx-auto max-w-lg p-6">
        <ErrorState error={me.error} onRetry={() => void me.refetch()} />
      </div>
    );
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
