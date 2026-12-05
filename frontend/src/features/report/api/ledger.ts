import { useQuery } from "@tanstack/react-query";

import { api } from "../../../shared/api/client";
import type { Ledger } from "../../../shared/api/types";

export function useLedger(classId: string) {
  return useQuery({
    queryKey: ["classes", classId, "ledger"],
    queryFn: () => api.get<Ledger>(`/classes/${classId}/ledger`),
  });
}

export function ledgerExportUrl(classId: string, format: "xlsx" | "pdf"): string {
  return `/api/v1/classes/${classId}/ledger/export?format=${format}`;
}
