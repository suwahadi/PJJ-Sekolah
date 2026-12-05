import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { api, query } from "../../../shared/api/client";
import type { Assignment, Submission } from "../../../shared/api/types";

export const assignmentKeys = {
  list: (classroomId: string) => ["classrooms", classroomId, "assignments"] as const,
  detail: (id: string) => ["assignments", id] as const,
  history: (id: string, studentId?: string) => ["assignments", id, "history", studentId ?? "me"] as const,
};

export function useAssignments(classroomId: string) {
  return useQuery({
    queryKey: assignmentKeys.list(classroomId),
    queryFn: () => api.get<Assignment[]>(`/classrooms/${classroomId}/assignments`),
  });
}

export function useAssignment(id: string) {
  return useQuery({
    queryKey: assignmentKeys.detail(id),
    queryFn: () => api.get<Assignment>(`/assignments/${id}`),
  });
}

export function useSubmissionHistory(id: string, studentId?: string) {
  return useQuery({
    queryKey: assignmentKeys.history(id, studentId),
    queryFn: () => api.get<Submission[]>(`/assignments/${id}/history${query({ student_id: studentId })}`),
  });
}

export function useSubmitAssignment(id: string) {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (input: { text?: string; file_ids?: string[]; key: string }) =>
      api.post<Submission>(
        `/assignments/${id}/submissions`,
        {
          ...(input.text ? { text: input.text } : {}),
          ...(input.file_ids?.length ? { file_ids: input.file_ids } : {}),
        },
        input.key,
      ),
    onSuccess: () => {
      void client.invalidateQueries({ queryKey: assignmentKeys.detail(id) });
      void client.invalidateQueries({ queryKey: assignmentKeys.history(id) });
    },
  });
}
