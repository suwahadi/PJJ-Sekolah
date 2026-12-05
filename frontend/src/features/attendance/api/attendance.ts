import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { ApiError, api } from "../../../shared/api/client";
import type { AttendanceRecord, AttendanceView } from "../../../shared/api/types";

export const attendanceKeys = {
  meeting: (meetingId: string) => ["meetings", meetingId, "attendance"] as const,
};

export function useMeetingAttendance(meetingId: string) {
  return useQuery({
    queryKey: attendanceKeys.meeting(meetingId),
    queryFn: async () => {
      try {
        return await api.get<AttendanceView>(`/meetings/${meetingId}/attendance-session`);
      } catch (error) {
        if (error instanceof ApiError && error.status === 404) {
          return null;
        }
        throw error;
      }
    },
  });
}

export function useCheckIn(meetingId: string) {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (sessionId: string) =>
      api.post<AttendanceRecord>(`/attendance-sessions/${sessionId}/check-in`),
    onSuccess: () => client.invalidateQueries({ queryKey: attendanceKeys.meeting(meetingId) }),
  });
}
