import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { api } from "../../../shared/api/client";
import type { MaterialView, Meeting, MeetingRequest } from "../../../shared/api/types";

export const meetingKeys = {
  list: (classroomId: string) => ["classrooms", classroomId, "meetings"] as const,
  detail: (id: string) => ["meetings", id] as const,
  views: (id: string) => ["meetings", id, "views"] as const,
};

export function useMeetings(classroomId: string) {
  return useQuery({
    queryKey: meetingKeys.list(classroomId),
    queryFn: () => api.get<Meeting[]>(`/classrooms/${classroomId}/meetings`),
  });
}

export function useMeeting(id: string) {
  return useQuery({
    queryKey: meetingKeys.detail(id),
    queryFn: () => api.get<Meeting>(`/meetings/${id}`),
    enabled: id !== "",
  });
}

export function useMeetingViews(id: string) {
  return useQuery({
    queryKey: meetingKeys.views(id),
    queryFn: () => api.get<MaterialView[]>(`/meetings/${id}/views`),
  });
}

export function useSaveMeeting(classroomId: string, id?: string) {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (body: MeetingRequest) =>
      id
        ? api.put<Meeting>(`/meetings/${id}`, body)
        : api.post<Meeting>(`/classrooms/${classroomId}/meetings`, body),
    onSuccess: (meeting) => {
      client.setQueryData(meetingKeys.detail(meeting.id), meeting);
      void client.invalidateQueries({ queryKey: meetingKeys.list(classroomId) });
    },
  });
}

export function useDeleteMeeting(classroomId: string) {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (id: string) => api.delete<null>(`/meetings/${id}`),
    onSuccess: () => client.invalidateQueries({ queryKey: meetingKeys.list(classroomId) }),
  });
}
