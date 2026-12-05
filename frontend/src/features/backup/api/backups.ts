import { useInfiniteQuery, useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { api, query } from "../../../shared/api/client";
import type { Backup, PageMeta, SystemStatus } from "../../../shared/api/types";

const backupKeys = {
  list: ["admin", "backups"] as const,
  status: ["admin", "system-status"] as const,
};

export function isBackupActive(backup: Backup): boolean {
  return (
    backup.status === "pending" ||
    backup.status === "running" ||
    backup.restore_status === "pending" ||
    backup.restore_status === "running"
  );
}

export function useBackups() {
  return useInfiniteQuery({
    queryKey: backupKeys.list,
    initialPageParam: "",
    queryFn: ({ pageParam }) =>
      api.page<Backup[], PageMeta>(`/admin/backups${query({ limit: 20, cursor: pageParam })}`),
    getNextPageParam: (last) => last.meta?.next_cursor ?? undefined,
    refetchInterval: (state) =>
      state.state.data?.pages.some((page) => page.data.some(isBackupActive)) ? 3000 : false,
  });
}

export function useSystemStatus() {
  return useQuery({
    queryKey: backupKeys.status,
    queryFn: () => api.get<SystemStatus>("/admin/system/status"),
  });
}

export function useRunBackup() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: () => api.post<Backup>("/admin/backups"),
    onSuccess: async () => {
      await client.invalidateQueries({ queryKey: backupKeys.list });
      await client.invalidateQueries({ queryKey: backupKeys.status });
    },
  });
}

export function useRestoreBackup() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: ({ id, password }: { id: string; password: string }) =>
      api.post<Backup>(`/admin/backups/${id}/restore`, { password }),
    onSuccess: async () => {
      await client.invalidateQueries({ queryKey: backupKeys.list });
    },
  });
}

export function backupDownloadUrl(id: string): string {
  return `/api/v1/admin/backups/${id}/download`;
}
