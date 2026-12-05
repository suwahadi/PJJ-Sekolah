import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { api, query } from "../../../shared/api/client";
import { invalidateClassroomScope } from "../../../shared/api/invalidate";
import type {
  Assignment,
  AssignmentRequest,
  DuplicateFile,
  GradeResult,
  Submission,
  SubmissionRosterEntry,
} from "../../../shared/api/types";

export const assignmentKeys = {
  list: (classroomId: string) => ["classrooms", classroomId, "assignments"] as const,
  detail: (id: string) => ["assignments", id] as const,
  history: (id: string, studentId?: string) => ["assignments", id, "history", studentId ?? "me"] as const,
  roster: (id: string) => ["assignments", id, "submissions"] as const,
  duplicates: (id: string) => ["assignments", id, "duplicates"] as const,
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
    enabled: id !== "",
  });
}

export function useSubmissionHistory(id: string, studentId?: string, enabled = true) {
  return useQuery({
    enabled,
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
      void invalidateClassroomScope(client, "assignments");
    },
  });
}

export function useSaveAssignment(classroomId: string, id?: string) {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (body: AssignmentRequest) =>
      id
        ? api.put<Assignment>(`/assignments/${id}`, body)
        : api.post<Assignment>(`/classrooms/${classroomId}/assignments`, body),
    onSuccess: (assignment) => {
      client.setQueryData(assignmentKeys.detail(assignment.id), assignment);
      void client.invalidateQueries({ queryKey: assignmentKeys.list(classroomId) });
    },
  });
}

export function useDeleteAssignment(classroomId: string) {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (id: string) => api.delete<null>(`/assignments/${id}`),
    onSuccess: () => client.invalidateQueries({ queryKey: assignmentKeys.list(classroomId) }),
  });
}

export function useSubmissionRoster(id: string) {
  return useQuery({
    queryKey: assignmentKeys.roster(id),
    queryFn: () => api.get<SubmissionRosterEntry[]>(`/assignments/${id}/submissions`),
  });
}

export function useDuplicates(id: string) {
  return useQuery({
    queryKey: assignmentKeys.duplicates(id),
    queryFn: () => api.get<DuplicateFile[]>(`/assignments/${id}/duplicates`),
  });
}

export function useGradeSubmission(assignmentId: string) {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (input: { submissionId: string; score: number; feedback: string }) =>
      api.put<GradeResult>(`/submissions/${input.submissionId}/grade`, {
        score: input.score,
        ...(input.feedback ? { feedback: input.feedback } : {}),
      }),
    onSuccess: () => {
      void client.invalidateQueries({ queryKey: assignmentKeys.roster(assignmentId) });
      void client.invalidateQueries({ queryKey: ["assignments", assignmentId, "history"] });
      void invalidateClassroomScope(client, "grades");
    },
  });
}
