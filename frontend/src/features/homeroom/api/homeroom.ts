import { useInfiniteQuery, useMutation, useQuery } from "@tanstack/react-query";

import { api, query } from "../../../shared/api/client";
import type { Account, Ledger, PageMeta } from "../../../shared/api/types";

export function useHomeroomStudents(search: string) {
  return useInfiniteQuery({
    queryKey: ["homeroom", "students", search],
    initialPageParam: "",
    queryFn: ({ pageParam }) =>
      api.page<Account[], PageMeta>(
        `/homeroom/students${query({ q: search, limit: 50, cursor: pageParam })}`,
      ),
    getNextPageParam: (last) => last.meta?.next_cursor ?? undefined,
  });
}

export function useResetStudentPassword() {
  return useMutation({
    mutationFn: (studentId: string) =>
      api.post<{ temporary_password: string }>(`/homeroom/students/${studentId}/reset-password`),
  });
}

export function useLedger(classId: string) {
  return useQuery({
    queryKey: ["classes", classId, "ledger"],
    queryFn: () => api.get<Ledger>(`/classes/${classId}/ledger`),
  });
}

export function ledgerExportUrl(classId: string, format: "xlsx" | "pdf"): string {
  return `/api/v1/classes/${classId}/ledger/export?format=${format}`;
}
