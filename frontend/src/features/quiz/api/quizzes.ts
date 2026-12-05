import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { api } from "../../../shared/api/client";
import { invalidateClassroomScope } from "../../../shared/api/invalidate";
import type {
  Attempt,
  AttemptTimeline,
  AttemptView,
  EssayAnswer,
  ProctorRequest,
  Quiz,
  QuizRequest,
  QuestionStat,
} from "../../../shared/api/types";

export const quizKeys = {
  list: (classroomId: string) => ["classrooms", classroomId, "quizzes"] as const,
  detail: (id: string) => ["quizzes", id] as const,
  attempts: (id: string) => ["quizzes", id, "attempts"] as const,
  attempt: (id: string) => ["attempts", id] as const,
  essays: (id: string) => ["quizzes", id, "essays"] as const,
  analysis: (id: string) => ["quizzes", id, "analysis"] as const,
  timeline: (id: string) => ["attempts", id, "timeline"] as const,
};

export function useQuizzes(classroomId: string) {
  return useQuery({
    queryKey: quizKeys.list(classroomId),
    queryFn: () => api.get<Quiz[]>(`/classrooms/${classroomId}/quizzes`),
  });
}

export function useQuiz(id: string) {
  return useQuery({
    queryKey: quizKeys.detail(id),
    queryFn: () => api.get<Quiz>(`/quizzes/${id}`),
    enabled: id !== "",
  });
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

export function useSaveQuiz(classroomId: string, id?: string) {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (body: QuizRequest) =>
      id ? api.put<Quiz>(`/quizzes/${id}`, body) : api.post<Quiz>(`/classrooms/${classroomId}/quizzes`, body),
    onSuccess: (quiz) => {
      client.setQueryData(quizKeys.detail(quiz.id), quiz);
      void client.invalidateQueries({ queryKey: quizKeys.list(classroomId) });
    },
  });
}

export function useDeleteQuiz(classroomId: string) {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (id: string) => api.delete<null>(`/quizzes/${id}`),
    onSuccess: () => client.invalidateQueries({ queryKey: quizKeys.list(classroomId) }),
  });
}

export type ProctorAction = "unlock" | "extend" | "reset";

export function useProctor(quizId: string) {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (input: { attemptId: string; action: ProctorAction; body: ProctorRequest }) =>
      api.post<Attempt>(`/attempts/${input.attemptId}/${input.action}`, input.body),
    onSuccess: () => client.invalidateQueries({ queryKey: quizKeys.attempts(quizId) }),
  });
}

export function useAttemptTimeline(attemptId: string) {
  return useQuery({
    queryKey: quizKeys.timeline(attemptId),
    queryFn: () => api.get<AttemptTimeline>(`/attempts/${attemptId}/timeline`),
    enabled: attemptId !== "",
  });
}

export function useEssays(quizId: string) {
  return useQuery({
    queryKey: quizKeys.essays(quizId),
    queryFn: () => api.get<EssayAnswer[]>(`/quizzes/${quizId}/essays`),
  });
}

export function useScoreEssay(quizId: string) {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (input: { answerId: string; score: number }) =>
      api.put<Attempt>(`/attempt-answers/${input.answerId}/score`, { score: input.score }),
    onSuccess: () => {
      void client.invalidateQueries({ queryKey: quizKeys.essays(quizId) });
      void client.invalidateQueries({ queryKey: quizKeys.attempts(quizId) });
      void invalidateClassroomScope(client, "grades");
    },
  });
}

export function useQuizAnalysis(quizId: string) {
  return useQuery({
    queryKey: quizKeys.analysis(quizId),
    queryFn: () => api.get<QuestionStat[]>(`/quizzes/${quizId}/analysis`),
  });
}
