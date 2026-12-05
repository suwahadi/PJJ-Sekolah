import { useInfiniteQuery, useQuery } from "@tanstack/react-query";

import { api, query } from "../../../shared/api/client";
import type { Announcement, PageMeta } from "../../../shared/api/types";

export const announcementKeys = {
  all: ["announcements"] as const,
  pinned: ["announcements", "pinned"] as const,
  feed: ["announcements", "feed"] as const,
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
  });
}
