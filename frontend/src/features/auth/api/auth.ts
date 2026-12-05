import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { ApiError, api } from "../../../shared/api/client";
import type { Me } from "../../../shared/api/types";
import { clearLocalData } from "../../../shared/lib/local-data";
import { flushAnswers } from "../../quiz/lib/answer-queue";
import { flushExamEvents } from "../../quiz/lib/exam-events";

export const meQueryKey = ["auth", "me"] as const;

export function useMe() {
  return useQuery({
    queryKey: meQueryKey,
    queryFn: async () => {
      try {
        return await api.get<Me>("/auth/me");
      } catch (error) {
        if (error instanceof ApiError && error.status === 401) {
          return null;
        }
        throw error;
      }
    },
    staleTime: 60_000,
  });
}

export function useLogin() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (input: { identifier: string; password: string }) => api.post<Me>("/auth/login", input),
    onSuccess: (me) => client.setQueryData(meQueryKey, me),
  });
}

export function useChangePassword() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (input: { current_password: string; new_password: string }) =>
      api.put<Me>("/auth/password", input),
    onSuccess: (me) => client.setQueryData(meQueryKey, me),
  });
}

export function useLogout() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: async () => {
      await Promise.allSettled([flushAnswers(), flushExamEvents()]);
      return api.post<undefined>("/auth/logout");
    },
    onSettled: async () => {
      await clearLocalData();
      client.setQueryData(meQueryKey, null);
      client.clear();
    },
  });
}

export function useRequestReset() {
  return useMutation({
    mutationFn: (identifier: string) =>
      api.post<{ accepted: boolean }>("/auth/password-reset", { identifier }),
  });
}

export function useConfirmReset() {
  return useMutation({
    mutationFn: (input: { token: string; password: string }) =>
      api.post<undefined>("/auth/password-reset/confirm", input),
  });
}
