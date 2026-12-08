import { useInfiniteQuery, useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { api, query } from "../../../shared/api/client";
import type { Account, ImportJob, PageMeta, StudentRequest, TeacherRequest } from "../../../shared/api/types";

export type AccountKind = "teachers" | "students";

export interface AccountFilter {
  q: string;
  is_active: "" | "true" | "false";
  gender: "" | "male" | "female" | "unset";
  class_id: string;
}

export const userKeys = {
  all: ["admin", "accounts"] as const,
  list: (kind: AccountKind, filter: AccountFilter) => ["admin", "accounts", kind, filter] as const,
  detail: (kind: AccountKind, id: string) => ["admin", "accounts", kind, "detail", id] as const,
};

export function accountExportUrl(kind: AccountKind, filter: AccountFilter, format: "xlsx" | "csv") {
  return `/api/v1/admin/exports/${kind}${query({ ...filter, format })}`;
}

export function useAccounts(kind: AccountKind, filter: AccountFilter) {
  return useInfiniteQuery({
    queryKey: userKeys.list(kind, filter),
    initialPageParam: "",
    queryFn: ({ pageParam }) =>
      api.page<Account[], PageMeta>(`/admin/${kind}${query({ ...filter, limit: 50, cursor: pageParam })}`),
    getNextPageParam: (last) => last.meta?.next_cursor ?? undefined,
  });
}

export function useAccount(kind: AccountKind, id: string) {
  return useQuery({
    queryKey: userKeys.detail(kind, id),
    enabled: id !== "",
    queryFn: () => api.get<Account>(`/admin/${kind}/${id}`),
  });
}

function useAccountMutation<TInput, TResult>(mutationFn: (input: TInput) => Promise<TResult>) {
  const client = useQueryClient();
  return useMutation({
    mutationFn,
    onSuccess: async () => {
      await client.invalidateQueries({ queryKey: userKeys.all });
      await client.invalidateQueries({ queryKey: ["admin", "classes"] });
    },
  });
}

export interface SavedAccount {
  user: Account;
  initial_password?: string;
}

export function useSaveAccount(kind: AccountKind) {
  return useAccountMutation(
    async ({
      id,
      body,
    }: {
      id?: string | undefined;
      body: TeacherRequest | StudentRequest;
    }): Promise<SavedAccount> =>
      id
        ? { user: await api.put<Account>(`/admin/${kind}/${id}`, body) }
        : api.post<{ user: Account; initial_password: string }>(`/admin/${kind}`, body),
  );
}

export function useSetAccountStatus(kind: AccountKind) {
  return useAccountMutation(({ id, active }: { id: string; active: boolean }) =>
    api.put<Account>(`/admin/${kind}/${id}/status`, { is_active: active }),
  );
}

export function useMoveStudent() {
  return useAccountMutation(({ id, classId }: { id: string; classId: string }) =>
    api.put<Account>(`/admin/students/${id}/class`, { class_id: classId }),
  );
}

export function useAdminResetPassword() {
  return useAccountMutation((id: string) =>
    api.post<{ temporary_password: string }>(`/admin/users/${id}/reset-password`),
  );
}

export function useLogoutEverywhere() {
  return useMutation({
    mutationFn: (id: string) => api.post<null>(`/admin/users/${id}/logout`),
  });
}

export function useUploadImport(kind: AccountKind) {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (file: File) => {
      const form = new FormData();
      form.append("file", file);
      return api.upload<ImportJob>(`/admin/imports/${kind}`, form);
    },
    onSuccess: (job) => {
      client.setQueryData(["admin", "imports", job.id], job);
    },
  });
}

export function useImportJob(id: string) {
  return useQuery({
    queryKey: ["admin", "imports", id],
    enabled: id !== "",
    queryFn: () => api.get<ImportJob>(`/admin/imports/${id}`),
    refetchInterval: (state) => (state.state.data?.status === "committing" ? 1500 : false),
  });
}

export function useCommitImport() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (id: string) => api.post<ImportJob>(`/admin/imports/${id}/commit`),
    onSuccess: (job) => {
      client.setQueryData(["admin", "imports", job.id], job);
    },
  });
}

export function importTemplateUrl(kind: AccountKind, format: "xlsx" | "csv"): string {
  return `/api/v1/admin/import-templates/${kind}?format=${format}`;
}

export function useTeacherOptions() {
  return useQuery({
    queryKey: ["admin", "accounts", "teachers", "options"],
    staleTime: 5 * 60_000,
    queryFn: async () => {
      const teachers: Account[] = [];
      let cursor: string | null | undefined = "";
      do {
        const page: { data: Account[]; meta?: PageMeta } = await api.page<Account[], PageMeta>(
          `/admin/teachers${query({ is_active: "true", limit: 100, cursor })}`,
        );
        teachers.push(...page.data);
        cursor = page.meta?.next_cursor;
      } while (cursor);
      return teachers.sort((a, b) => a.full_name.localeCompare(b.full_name, "id"));
    },
  });
}
