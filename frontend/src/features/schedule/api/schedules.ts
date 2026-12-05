import { useQueries, useQuery } from "@tanstack/react-query";

import { api } from "../../../shared/api/client";
import type { Classroom, Schedule, TodaySchedule } from "../../../shared/api/types";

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
