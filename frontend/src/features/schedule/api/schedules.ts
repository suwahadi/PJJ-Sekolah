import { useMutation, useQueries, useQuery, useQueryClient } from "@tanstack/react-query";

import { api } from "../../../shared/api/client";
import type { Classroom, Schedule, ScheduleRequest, TodaySchedule } from "../../../shared/api/types";

export const scheduleKeys = {
  today: ["schedules", "today"] as const,
  classroom: (classroomId: string) => ["classrooms", classroomId, "schedules"] as const,
};

export function useTodaySchedules() {
  return useQuery({
    queryKey: scheduleKeys.today,
    queryFn: () => api.get<TodaySchedule[]>("/schedules/today"),
    refetchInterval: 60_000,
  });
}

export function useClassroomSchedules(classroomId: string) {
  return useQuery({
    queryKey: scheduleKeys.classroom(classroomId),
    queryFn: () => api.get<Schedule[]>(`/classrooms/${classroomId}/schedules`),
    staleTime: 10 * 60_000,
  });
}

export function useSchedulesFor(classrooms: Classroom[]) {
  return useQueries({
    queries: classrooms.map((classroom) => ({
      queryKey: scheduleKeys.classroom(classroom.id),
      queryFn: () => api.get<Schedule[]>(`/classrooms/${classroom.id}/schedules`),
      staleTime: 10 * 60_000,
    })),
  });
}

export function useSaveSchedule(classroomId: string) {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (input: { id?: string; body: ScheduleRequest }) =>
      input.id
        ? api.put<Schedule>(`/schedules/${input.id}`, input.body)
        : api.post<Schedule>(`/classrooms/${classroomId}/schedules`, input.body),
    onSuccess: () => {
      void client.invalidateQueries({ queryKey: scheduleKeys.classroom(classroomId) });
      void client.invalidateQueries({ queryKey: scheduleKeys.today });
    },
  });
}

export function useDeleteSchedule(classroomId: string) {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (id: string) => api.delete<null>(`/schedules/${id}`),
    onSuccess: () => {
      void client.invalidateQueries({ queryKey: scheduleKeys.classroom(classroomId) });
      void client.invalidateQueries({ queryKey: scheduleKeys.today });
    },
  });
}
