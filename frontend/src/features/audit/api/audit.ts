import { useInfiniteQuery } from "@tanstack/react-query";

import { api, query } from "../../../shared/api/client";
import type { AuditLog, PageMeta } from "../../../shared/api/types";

export interface AuditFilter {
  entity: string;
  action: string;
  from: string;
  to: string;
}

export function useAuditLogs(filter: AuditFilter) {
  return useInfiniteQuery({
    queryKey: ["admin", "audit", filter],
    initialPageParam: "",
    queryFn: ({ pageParam }) =>
      api.page<AuditLog[], PageMeta>(
        `/admin/audit-logs${query({ ...filter, limit: 30, cursor: pageParam })}`,
      ),
    getNextPageParam: (last) => last.meta?.next_cursor ?? undefined,
  });
}
