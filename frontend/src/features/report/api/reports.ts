import { useQuery } from "@tanstack/react-query";

import { api, query } from "../../../shared/api/client";
import type {
  ActivityReport,
  AtRiskReport,
  AttendanceMonthly,
  ReportDashboard,
} from "../../../shared/api/types";

export type ReportScope = { classroom_id: string } | { class_id: string };

export function useActivityReport(scope: ReportScope) {
  return useQuery({
    queryKey: ["reports", "activity", scope],
    queryFn: () => api.get<ActivityReport>(`/reports/activity${query(scope)}`),
  });
}

export function useAttendanceReport(scope: ReportScope, month: string) {
  return useQuery({
    queryKey: ["reports", "attendance-monthly", scope, month],
    queryFn: () => api.get<AttendanceMonthly>(`/reports/attendance-monthly${query({ ...scope, month })}`),
  });
}

export function useAtRiskReport(classId: string) {
  return useQuery({
    queryKey: ["reports", "at-risk", classId],
    queryFn: () => api.get<AtRiskReport>(`/reports/at-risk${query({ class_id: classId })}`),
  });
}

export function reportExportUrl(
  path: "attendance-monthly" | "login-cards",
  params: Record<string, string>,
): string {
  return `/api/v1/reports/${path}${query(params)}`;
}

export function useReportDashboard() {
  return useQuery({
    queryKey: ["reports", "dashboard"],
    queryFn: () => api.get<ReportDashboard>("/reports/dashboard"),
    refetchInterval: 60_000,
  });
}
