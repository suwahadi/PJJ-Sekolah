import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { ApiError, api } from "../../../shared/api/client";
import { invalidateClassroomScope } from "../../../shared/api/invalidate";
import type {
  AttendanceChange,
  AttendanceRecord,
  AttendanceSession,
  AttendanceView,
} from "../../../shared/api/types";

export const attendanceKeys = {
  meeting: (meetingId: string) => ["meetings", meetingId, "attendance"] as const,
};

const NO_SESSION_POLL_MS = 60_000;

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
    refetchInterval: (query) => (query.state.data ? false : NO_SESSION_POLL_MS),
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

export function useOpenAttendance(meetingId: string) {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (body: { opens_at?: string; closes_at?: string }) =>
      api.post<AttendanceSession>(`/meetings/${meetingId}/attendance-sessions`, body),
    onSuccess: () => client.invalidateQueries({ queryKey: attendanceKeys.meeting(meetingId) }),
  });
}

export function useCloseAttendance(meetingId: string) {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (sessionId: string) => api.post<AttendanceSession>(`/attendance-sessions/${sessionId}/close`),
    onSuccess: () => {
      void client.invalidateQueries({ queryKey: attendanceKeys.meeting(meetingId) });
      void invalidateClassroomScope(client, "grades");
    },
  });
}

export function useSetAttendance(meetingId: string) {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (input: { sessionId: string; studentId: string; change: AttendanceChange }) =>
      api.put<AttendanceRecord>(
        `/attendance-sessions/${input.sessionId}/students/${input.studentId}`,
        input.change,
      ),
    onSuccess: (record, input) => {
      client.setQueryData<AttendanceView | null>(attendanceKeys.meeting(meetingId), (view) =>
        view?.roster
          ? {
              ...view,
              roster: view.roster.map((entry) =>
                entry.student_id === input.studentId ? { ...entry, record } : entry,
              ),
            }
          : view,
      );
      void invalidateClassroomScope(client, "grades");
    },
  });
}
