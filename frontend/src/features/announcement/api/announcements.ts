import { useInfiniteQuery, useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { api, query } from "../../../shared/api/client";
import type { Announcement, AnnouncementInput, PageMeta, SchoolClass } from "../../../shared/api/types";

export const announcementKeys = {
  all: ["announcements"] as const,
  pinned: ["announcements", "pinned"] as const,
  feed: ["announcements", "feed"] as const,
  managed: ["announcements", "managed"] as const,
  detail: (id: string) => ["announcements", id] as const,
};

export function usePinnedAnnouncements() {
  return useQuery({
    queryKey: announcementKeys.pinned,
    queryFn: () => api.get<Announcement[]>(`/announcements${query({ pinned: true, limit: 10 })}`),
  });
}

export function useAnnouncementFeed(limit = 20) {
  return useInfiniteQuery({
    queryKey: [...announcementKeys.feed, limit],
    initialPageParam: "",
    queryFn: ({ pageParam }) =>
      api.page<Announcement[], PageMeta>(`/announcements${query({ limit, cursor: pageParam })}`),
    getNextPageParam: (last) => last.meta?.next_cursor ?? undefined,
  });
}

export function useAnnouncement(id: string) {
  return useQuery({
    queryKey: announcementKeys.detail(id),
    queryFn: () => api.get<Announcement>(`/announcements/${id}`),
    enabled: id !== "",
  });
}

export function useManagedAnnouncements(limit = 20) {
  return useInfiniteQuery({
    queryKey: [...announcementKeys.managed, limit],
    initialPageParam: "",
    queryFn: ({ pageParam }) =>
      api.page<Announcement[], PageMeta>(
        `/announcements${query({ scope: "managed", limit, cursor: pageParam })}`,
      ),
    getNextPageParam: (last) => last.meta?.next_cursor ?? undefined,
  });
}

export function useSaveAnnouncement(id?: string) {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (body: AnnouncementInput) =>
      id
        ? api.put<Announcement>(`/announcements/${id}`, body)
        : api.post<Announcement>("/announcements", body),
    onSuccess: () => client.invalidateQueries({ queryKey: announcementKeys.all }),
  });
}

export function useDeleteAnnouncement() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (id: string) => api.delete<null>(`/announcements/${id}`),
    onSuccess: () => client.invalidateQueries({ queryKey: announcementKeys.all }),
  });
}

export function useClassOptions(enabled: boolean) {
  return useQuery({
    queryKey: ["admin", "classes"],
    enabled,
    queryFn: () => api.get<SchoolClass[]>("/admin/classes"),
    staleTime: 10 * 60_000,
  });
}
