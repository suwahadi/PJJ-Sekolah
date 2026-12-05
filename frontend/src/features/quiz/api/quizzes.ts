import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { api } from "../../../shared/api/client";
import type { Attempt, AttemptView, Quiz } from "../../../shared/api/types";

export const quizKeys = {
  list: (classroomId: string) => ["classrooms", classroomId, "quizzes"] as const,
  detail: (id: string) => ["quizzes", id] as const,
  attempts: (id: string) => ["quizzes", id, "attempts"] as const,
  attempt: (id: string) => ["attempts", id] as const,
};

export function useQuizzes(classroomId: string) {
  return useQuery({
    queryKey: quizKeys.list(classroomId),
    queryFn: () => api.get<Quiz[]>(`/classrooms/${classroomId}/quizzes`),
  });
}

export function useQuiz(id: string) {
  return useQuery({ queryKey: quizKeys.detail(id), queryFn: () => api.get<Quiz>(`/quizzes/${id}`) });
}

export function useQuizAttempts(id: string) {
  return useQuery({
    queryKey: quizKeys.attempts(id),
    queryFn: () => api.get<Attempt[]>(`/quizzes/${id}/attempts`),
  });
}

export function useStartAttempt(quizId: string) {
  const client = useQueryClient();
  return useMutation({
    mutationFn: () => api.post<AttemptView>(`/quizzes/${quizId}/attempts`),
    onSuccess: (view) => client.setQueryData(quizKeys.attempt(view.attempt.id), view),
  });
}

export function useAttempt(id: string) {
  return useQuery({
    queryKey: quizKeys.attempt(id),
    queryFn: () => api.get<AttemptView>(`/attempts/${id}`),
    staleTime: Infinity,
    refetchOnReconnect: false,
  });
}

export function useSubmitAttempt(id: string) {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (key: string) => api.post<AttemptView>(`/attempts/${id}/submit`, undefined, key),
    onSuccess: (view) => {
      client.setQueryData(quizKeys.attempt(id), view);
      void client.invalidateQueries({ queryKey: quizKeys.attempts(view.attempt.quiz_id) });
      void client.invalidateQueries({ queryKey: quizKeys.detail(view.attempt.quiz_id) });
    },
  });
}
