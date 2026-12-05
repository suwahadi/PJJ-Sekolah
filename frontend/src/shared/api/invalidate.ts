import type { QueryClient } from "@tanstack/react-query";

export function invalidateClassroomScope(client: QueryClient, scope: string) {
  return client.invalidateQueries({
    predicate: (query) => query.queryKey[0] === "classrooms" && query.queryKey[2] === scope,
  });
}
