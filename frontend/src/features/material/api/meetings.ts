import { useQuery } from "@tanstack/react-query";

import { api } from "../../../shared/api/client";
import type { Meeting } from "../../../shared/api/types";

export const meetingKeys = {
  list: (classroomId: string) => ["classrooms", classroomId, "meetings"] as const,
  detail: (id: string) => ["meetings", id] as const,
};

export function useMeetings(classroomId: string) {
  return useQuery({
    queryKey: meetingKeys.list(classroomId),
    queryFn: () => api.get<Meeting[]>(`/classrooms/${classroomId}/meetings`),
  });
}

export function useMeeting(id: string) {
  return useQuery({ queryKey: meetingKeys.detail(id), queryFn: () => api.get<Meeting>(`/meetings/${id}`) });
}
