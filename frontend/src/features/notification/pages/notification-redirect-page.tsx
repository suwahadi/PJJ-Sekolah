import { useEffect, useState } from "react";
import { Navigate, useNavigate, useParams } from "react-router";

import { api, query } from "../../../shared/api/client";
import type { AppNotification } from "../../../shared/api/types";
import { Loading } from "../../../shared/ui/feedback";
import { useMarkRead } from "../api/notifications";
import { notificationTarget } from "../lib/target";

const LOOKUP_LIMIT = 100;

export default function NotificationRedirectPage() {
  const { notificationId = "" } = useParams();
  const navigate = useNavigate();
  const markRead = useMarkRead();
  const [missing, setMissing] = useState(false);
  const { mutate } = markRead;

  useEffect(() => {
    let cancelled = false;
    void (async () => {
      try {
        const list = await api.get<AppNotification[]>(`/notifications${query({ limit: LOOKUP_LIMIT })}`);
        const item = list.find((entry) => entry.id === notificationId);
        if (!item) {
          throw new Error("missing");
        }
        if (!item.read_at) {
          mutate({ ids: [item.id] });
        }
        const target = await notificationTarget(item);
        if (!cancelled) {
          void navigate(target, { replace: true });
        }
      } catch {
        if (!cancelled) {
          setMissing(true);
        }
      }
    })();
    return () => {
      cancelled = true;
    };
  }, [notificationId, navigate, mutate]);

  return missing ? <Navigate to="/notifications" replace /> : <Loading />;
}
