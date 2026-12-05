import { useQuery } from "@tanstack/react-query";

import { api } from "../../../shared/api/client";
import type { Classroom, ClassroomMembers } from "../../../shared/api/types";

export const classroomKeys = {
  all: ["classrooms"] as const,
  detail: (id: string) => ["classrooms", id] as const,
  members: (id: string) => ["classrooms", id, "members"] as const,
};

export function useClassrooms() {
  return useQuery({
    queryKey: classroomKeys.all,
    queryFn: () => api.get<Classroom[]>("/classrooms"),
    staleTime: 5 * 60_000,
  });
}

export function useClassroom(id: string) {
  return useQuery({
    queryKey: classroomKeys.detail(id),
    queryFn: () => api.get<Classroom>(`/classrooms/${id}`),
    staleTime: 5 * 60_000,
    enabled: id !== "",
  });
}

export function useClassroomMembers(id: string) {
  return useQuery({
    queryKey: classroomKeys.members(id),
    queryFn: () => api.get<ClassroomMembers>(`/classrooms/${id}/members`),
  });
}
