import { useInfiniteQuery, useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { api, query } from "../../../shared/api/client";
import type { AppNotification, NotificationPreferences, PageMeta } from "../../../shared/api/types";

export const notificationKeys = {
  all: ["notifications"] as const,
  unread: ["notifications", "unread"] as const,
  feed: (limit: number) => ["notifications", "feed", limit] as const,
  preferences: ["notification-preferences"] as const,
};

export function useUnreadCount() {
  return useQuery({
    queryKey: notificationKeys.unread,
    queryFn: () => api.get<{ unread_count: number }>("/notifications/unread-count"),
    refetchInterval: 120_000,
    select: (data) => data.unread_count,
  });
}

export function useNotificationFeed(limit = 20) {
  return useInfiniteQuery({
    queryKey: notificationKeys.feed(limit),
    initialPageParam: "",
    queryFn: ({ pageParam }) =>
      api.page<AppNotification[], PageMeta>(`/notifications${query({ limit, cursor: pageParam })}`),
    getNextPageParam: (last) => last.meta?.next_cursor ?? undefined,
  });
}

export function useMarkRead() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (input: { ids?: string[]; all?: boolean }) =>
      api.post<{ unread_count: number }>("/notifications/read", input),
    onSuccess: (data) => {
      client.setQueryData(notificationKeys.unread, data);
      void client.invalidateQueries({ queryKey: ["notifications", "feed"] });
    },
  });
}

export function useNotificationPreferences() {
  return useQuery({
    queryKey: notificationKeys.preferences,
    queryFn: () => api.get<NotificationPreferences>("/notification-preferences"),
  });
}

export function useUpdatePreferences() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (input: { muted: string[] }) =>
      api.put<NotificationPreferences>("/notification-preferences", input),
    onSuccess: (data) => client.setQueryData(notificationKeys.preferences, data),
  });
}
