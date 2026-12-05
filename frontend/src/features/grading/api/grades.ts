import { useMutation, useQueries, useQuery, useQueryClient } from "@tanstack/react-query";

import { api } from "../../../shared/api/client";
import type { Classroom, GradeRecap, Weights } from "../../../shared/api/types";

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

export function useSaveWeights(classroomId: string) {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (weights: Weights) => api.put<Weights>(`/classrooms/${classroomId}/grade-weights`, weights),
    onSuccess: () => {
      void client.invalidateQueries({ queryKey: gradeKeys.classroom(classroomId) });
      void client.invalidateQueries({ queryKey: ["classrooms", classroomId] });
    },
  });
}

export function gradeExportUrl(classroomId: string, format: "xlsx" | "pdf"): string {
  return `/api/v1/classrooms/${classroomId}/grades/export?format=${format}`;
}
