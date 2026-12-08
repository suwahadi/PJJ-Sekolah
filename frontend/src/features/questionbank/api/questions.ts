import { useInfiniteQuery, useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { api, query } from "../../../shared/api/client";
import type {
  Catalog,
  Difficulty,
  PageMeta,
  Question,
  QuestionImport,
  QuestionRequest,
  QuestionType,
} from "../../../shared/api/types";

export interface QuestionFilter {
  type?: QuestionType | "";
  difficulty?: Difficulty | "";
  tag?: string;
  search?: string;
}

export const questionKeys = {
  subjects: ["subjects"] as const,
  list: (subjectId: string) => ["subjects", subjectId, "questions"] as const,
  filtered: (subjectId: string, filter: QuestionFilter) =>
    ["subjects", subjectId, "questions", filter] as const,
  tags: (subjectId: string) => ["subjects", subjectId, "question-tags"] as const,
  detail: (id: string) => ["questions", id] as const,
};

const PAGE_SIZE = 30;

export function useSubjects(enabled = true) {
  return useQuery({
    queryKey: questionKeys.subjects,
    enabled,
    queryFn: () => api.get<Catalog[]>("/subjects"),
    staleTime: 10 * 60_000,
  });
}

export function useQuestions(subjectId: string, filter: QuestionFilter) {
  return useInfiniteQuery({
    queryKey: questionKeys.filtered(subjectId, filter),
    enabled: subjectId !== "",
    initialPageParam: "",
    queryFn: ({ pageParam }) =>
      api.page<Question[], PageMeta>(
        `/subjects/${subjectId}/questions${query({ ...filter, limit: PAGE_SIZE, cursor: pageParam })}`,
      ),
    getNextPageParam: (last) => last.meta?.next_cursor ?? undefined,
  });
}

export function useQuestionTags(subjectId: string) {
  return useQuery({
    queryKey: questionKeys.tags(subjectId),
    enabled: subjectId !== "",
    queryFn: () => api.get<string[]>(`/subjects/${subjectId}/question-tags`),
  });
}

export function useQuestion(id: string) {
  return useQuery({
    queryKey: questionKeys.detail(id),
    enabled: id !== "",
    queryFn: () => api.get<Question>(`/questions/${id}`),
  });
}

export function useSaveQuestion(subjectId: string, id?: string) {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (body: QuestionRequest) =>
      id
        ? api.put<Question>(`/questions/${id}`, body)
        : api.post<Question>(`/subjects/${subjectId}/questions`, body),
    onSuccess: (question) => {
      if (question.id) {
        client.setQueryData(questionKeys.detail(question.id), question);
      }
      void client.invalidateQueries({ queryKey: questionKeys.list(subjectId) });
      void client.invalidateQueries({ queryKey: questionKeys.tags(subjectId) });
    },
  });
}

export function useDeleteQuestion(subjectId: string) {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (id: string) => api.delete<null>(`/questions/${id}`),
    onSuccess: () => client.invalidateQueries({ queryKey: questionKeys.list(subjectId) }),
  });
}

export type SheetFormat = "xlsx" | "csv";

export function questionTemplateUrl(subjectId: string, format: SheetFormat) {
  return `/api/v1/subjects/${subjectId}/questions/template${query({ format })}`;
}

export function questionExportUrl(subjectId: string, filter: QuestionFilter, format: SheetFormat) {
  return `/api/v1/subjects/${subjectId}/questions/export${query({ ...filter, format })}`;
}

export function useImportQuestionsFile(subjectId: string) {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (input: { file: File; commit: boolean }) => {
      const form = new FormData();
      form.append("file", input.file);
      return api.upload<QuestionImport>(
        `/subjects/${subjectId}/questions/import-file${query({ commit: input.commit })}`,
        form,
      );
    },
    onSuccess: (_, input) => {
      if (input.commit) {
        void client.invalidateQueries({ queryKey: questionKeys.list(subjectId) });
        void client.invalidateQueries({ queryKey: questionKeys.tags(subjectId) });
      }
    },
  });
}

export function useImportQuestions(subjectId: string) {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (input: { text: string; commit: boolean }) =>
      api.post<QuestionImport>(`/subjects/${subjectId}/questions/import`, input),
    onSuccess: (_, input) => {
      if (input.commit) {
        void client.invalidateQueries({ queryKey: questionKeys.list(subjectId) });
        void client.invalidateQueries({ queryKey: questionKeys.tags(subjectId) });
      }
    },
  });
}
