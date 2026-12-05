import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { api } from "../../../shared/api/client";
import { invalidateClassroomScope } from "../../../shared/api/invalidate";
import type { Post, Thread } from "../../../shared/api/types";

export const discussionKeys = {
  threads: (classroomId: string) => ["classrooms", classroomId, "threads"] as const,
  thread: (id: string) => ["threads", id] as const,
  posts: (id: string) => ["threads", id, "posts"] as const,
};

export function useThreads(classroomId: string) {
  return useQuery({
    queryKey: discussionKeys.threads(classroomId),
    queryFn: () => api.get<Thread[]>(`/classrooms/${classroomId}/threads`),
  });
}

export function useThread(id: string) {
  return useQuery({ queryKey: discussionKeys.thread(id), queryFn: () => api.get<Thread>(`/threads/${id}`) });
}

export function usePosts(id: string) {
  return useQuery({
    queryKey: discussionKeys.posts(id),
    queryFn: () => api.get<Post[]>(`/threads/${id}/posts`),
  });
}

export function useCreateThread(classroomId: string) {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (input: { title: string; body: string }) =>
      api.post<Thread>(`/classrooms/${classroomId}/threads`, input),
    onSuccess: () => client.invalidateQueries({ queryKey: discussionKeys.threads(classroomId) }),
  });
}

export function useCreatePost(threadId: string) {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (body: string) => api.post<Post>(`/threads/${threadId}/posts`, { body }),
    onSuccess: () => {
      void client.invalidateQueries({ queryKey: discussionKeys.posts(threadId) });
      void invalidateClassroomScope(client, "threads");
    },
  });
}

export function useDeletePost(threadId: string) {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (postId: string) => api.delete<undefined>(`/posts/${postId}`),
    onSuccess: () => {
      void client.invalidateQueries({ queryKey: discussionKeys.posts(threadId) });
      void invalidateClassroomScope(client, "threads");
    },
  });
}

export function usePinPost(threadId: string) {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (input: { id: string; pinned: boolean }) =>
      api.put<Post>(`/posts/${input.id}/pin`, { pinned: input.pinned }),
    onSuccess: () => client.invalidateQueries({ queryKey: discussionKeys.posts(threadId) }),
  });
}

export function usePinThread(classroomId: string) {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (input: { id: string; pinned: boolean }) =>
      api.put<Thread>(`/threads/${input.id}/pin`, { pinned: input.pinned }),
    onSuccess: () => client.invalidateQueries({ queryKey: discussionKeys.threads(classroomId) }),
  });
}

export function useDeleteThread(classroomId: string) {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (id: string) => api.delete<undefined>(`/threads/${id}`),
    onSuccess: () => client.invalidateQueries({ queryKey: discussionKeys.threads(classroomId) }),
  });
}
