import type { Catalog } from "../../../shared/api/types";
import { useMe } from "../../auth/api/auth";
import { useClassrooms } from "../../classroom/api/classrooms";
import { useSubjects } from "../api/questions";

export function useSubjectOptions(): { subjects: Catalog[]; pending: boolean } {
  const me = useMe();
  const isAdmin = me.data?.user.role === "admin";
  const classrooms = useClassrooms();
  const subjects = useSubjects(isAdmin);
  if (isAdmin) {
    return { subjects: subjects.data ?? [], pending: subjects.isPending };
  }
  const seen = new Map<string, Catalog>();
  for (const room of classrooms.data ?? []) {
    if (!seen.has(room.subject_id)) {
      seen.set(room.subject_id, { id: room.subject_id, code: room.subject_code, name: room.subject_name });
    }
  }
  return {
    subjects: [...seen.values()].sort((a, b) => a.name.localeCompare(b.name, "id")),
    pending: classrooms.isPending,
  };
}
