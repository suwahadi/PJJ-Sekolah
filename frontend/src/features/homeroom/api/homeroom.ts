import { useInfiniteQuery, useMutation } from "@tanstack/react-query";

import { api, query } from "../../../shared/api/client";
import type { Account, PageMeta } from "../../../shared/api/types";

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
