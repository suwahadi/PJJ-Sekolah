import { useQuery } from "@tanstack/react-query";
import { useEffect, useRef } from "react";
import { Navigate, useParams } from "react-router";

import { ApiError, api } from "../../../shared/api/client";
import type { AppNotification } from "../../../shared/api/types";
import { t } from "../../../shared/lib/i18n";
import { ButtonLink } from "../../../shared/ui/button";
import { EmptyState, Loading } from "../../../shared/ui/feedback";
import { useMarkRead } from "../api/notifications";
import { notificationTarget } from "../lib/target";

async function findNotification(id: string): Promise<AppNotification | null> {
  try {
    return await api.get<AppNotification>(`/notifications/${encodeURIComponent(id)}`);
  } catch (error) {
    if (error instanceof ApiError && error.status === 404) {
      return null;
    }
    throw error;
  }
}

async function resolve(id: string): Promise<{ item: AppNotification; target: string } | null> {
  const item = await findNotification(id);
  if (!item) {
    return null;
  }
  try {
    return { item, target: await notificationTarget(item) };
  } catch {
    return null;
  }
}

export default function NotificationRedirectPage() {
  const { notificationId = "" } = useParams();
  const { mutate } = useMarkRead();
  const marked = useRef<string | null>(null);
  const lookup = useQuery({
    queryKey: ["notifications", "redirect", notificationId],
    queryFn: () => resolve(notificationId),
    staleTime: Infinity,
    retry: false,
  });
  const found = lookup.data;

  useEffect(() => {
    if (found && !found.item.read_at && marked.current !== found.item.id) {
      marked.current = found.item.id;
      mutate({ ids: [found.item.id] });
    }
  }, [found, mutate]);

  if (lookup.isPending) {
    return <Loading />;
  }
  if (found) {
    return <Navigate to={found.target} replace />;
  }
  return (
    <EmptyState
      icon="bell"
      title={t("notification.target_missing")}
      action={<ButtonLink to="/notifications">{t("notification.back_to_list")}</ButtonLink>}
    />
  );
}
