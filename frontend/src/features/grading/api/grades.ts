import { useQueries, useQuery } from "@tanstack/react-query";

import { api } from "../../../shared/api/client";
import type { Classroom, GradeRecap } from "../../../shared/api/types";

export const gradeKeys = {
  classroom: (classroomId: string) => ["classrooms", classroomId, "grades"] as const,
};

function fetchGrades(classroomId: string) {
  return api.get<GradeRecap>(`/classrooms/${classroomId}/grades`);
}

export function useClassroomGrades(classroomId: string) {
  return useQuery({ queryKey: gradeKeys.classroom(classroomId), queryFn: () => fetchGrades(classroomId) });
}

export function useGradesFor(classrooms: Classroom[]) {
  return useQueries({
    queries: classrooms.map((classroom) => ({
      queryKey: gradeKeys.classroom(classroom.id),
      queryFn: () => fetchGrades(classroom.id),
      staleTime: 5 * 60_000,
    })),
  });
}
