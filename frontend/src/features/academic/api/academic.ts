import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { api, query } from "../../../shared/api/client";
import type {
  AcademicYear,
  AcademicYearRequest,
  Catalog,
  CatalogRequest,
  ClassRequest,
  SchoolClass,
  Semester,
  SemesterRequest,
  TeachingAssignment,
} from "../../../shared/api/types";

export const academicKeys = {
  all: ["admin"] as const,
  years: ["admin", "years"] as const,
  semesters: ["admin", "semesters"] as const,
  classes: ["admin", "classes"] as const,
  majors: ["admin", "majors"] as const,
  subjects: ["subjects"] as const,
  teaching: ["admin", "teaching"] as const,
};

export function useAcademicYears() {
  return useQuery({
    queryKey: academicKeys.years,
    queryFn: () => api.get<AcademicYear[]>("/admin/academic-years"),
  });
}

const SNAPSHOT_POLL_MS = 5_000;

export function useSemesters(academicYearId = "") {
  return useQuery({
    queryKey: [...academicKeys.semesters, academicYearId],
    queryFn: () => api.get<Semester[]>(`/admin/semesters${query({ academic_year_id: academicYearId })}`),
    refetchInterval: (state) =>
      state.state.data?.some((semester) => semester.snapshot_pending > 0) ? SNAPSHOT_POLL_MS : false,
  });
}

export function useAdminClasses(academicYearId = "") {
  return useQuery({
    queryKey: [...academicKeys.classes, academicYearId],
    queryFn: () => api.get<SchoolClass[]>(`/admin/classes${query({ academic_year_id: academicYearId })}`),
  });
}

export function useMajors() {
  return useQuery({
    queryKey: academicKeys.majors,
    queryFn: () => api.get<Catalog[]>("/admin/majors"),
  });
}

export function useAllSubjects() {
  return useQuery({
    queryKey: academicKeys.subjects,
    queryFn: () => api.get<Catalog[]>("/subjects"),
  });
}

export function useTeachingAssignments(semesterId: string, classId: string) {
  return useQuery({
    queryKey: [...academicKeys.teaching, semesterId, classId],
    enabled: semesterId !== "",
    queryFn: () =>
      api.get<TeachingAssignment[]>(
        `/admin/teaching-assignments${query({ semester_id: semesterId, class_id: classId })}`,
      ),
  });
}

function useAdminMutation<TInput, TResult>(
  mutationFn: (input: TInput) => Promise<TResult>,
  keys: readonly (readonly string[])[],
) {
  const client = useQueryClient();
  return useMutation({
    mutationFn,
    onSuccess: async () => {
      await Promise.all(keys.map((queryKey) => client.invalidateQueries({ queryKey })));
    },
  });
}

export function useSaveAcademicYear() {
  return useAdminMutation(
    ({ id, body }: { id?: string | undefined; body: AcademicYearRequest }) =>
      id
        ? api.put<AcademicYear>(`/admin/academic-years/${id}`, body)
        : api.post<AcademicYear>("/admin/academic-years", body),
    [academicKeys.years],
  );
}

export function useDeleteAcademicYear() {
  return useAdminMutation(
    (id: string) => api.delete<null>(`/admin/academic-years/${id}`),
    [academicKeys.years, academicKeys.semesters],
  );
}

export function useSaveSemester() {
  return useAdminMutation(
    ({ id, body }: { id?: string | undefined; body: SemesterRequest }) =>
      id
        ? api.put<Semester>(`/admin/semesters/${id}`, { starts_on: body.starts_on, ends_on: body.ends_on })
        : api.post<Semester>("/admin/semesters", body),
    [academicKeys.semesters],
  );
}

export function useDeleteSemester() {
  return useAdminMutation(
    (id: string) => api.delete<null>(`/admin/semesters/${id}`),
    [academicKeys.semesters],
  );
}

export type SemesterAction = { kind: "activate" } | { kind: "lock" } | { kind: "unlock"; reason: string };

export function useSemesterAction() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: ({ id, action }: { id: string; action: SemesterAction }) => {
      switch (action.kind) {
        case "activate":
          return api.post<Semester>(`/admin/semesters/${id}/activate`);
        case "lock":
          return api.post<Semester>(`/admin/semesters/${id}/grade-lock`);
        case "unlock":
          return api.post<Semester>(`/admin/semesters/${id}/grade-unlock`, { reason: action.reason });
      }
    },
    onSuccess: async () => {
      await client.invalidateQueries();
    },
  });
}

export interface CopyAssignmentsInput {
  source_semester_id: string;
  class_map?: { from_class_id: string; to_class_id: string }[];
  promote_students?: boolean;
}

export function useCopyAssignments(targetId: string) {
  return useAdminMutation(
    (body: CopyAssignmentsInput) =>
      api.post<{ created: number; skipped: number; promoted: number }>(
        `/admin/semesters/${targetId}/copy-assignments`,
        body,
      ),
    [academicKeys.teaching, academicKeys.classes],
  );
}

export function useSaveCatalog(kind: "majors" | "subjects") {
  return useAdminMutation(
    ({ id, body }: { id?: string | undefined; body: CatalogRequest }) =>
      id ? api.put<Catalog>(`/admin/${kind}/${id}`, body) : api.post<Catalog>(`/admin/${kind}`, body),
    [kind === "majors" ? academicKeys.majors : academicKeys.subjects],
  );
}

export function useDeleteCatalog(kind: "majors" | "subjects") {
  return useAdminMutation(
    (id: string) => api.delete<null>(`/admin/${kind}/${id}`),
    [kind === "majors" ? academicKeys.majors : academicKeys.subjects],
  );
}

export function useSaveClass() {
  return useAdminMutation(
    ({ id, body }: { id?: string | undefined; body: ClassRequest }) =>
      id ? api.put<SchoolClass>(`/admin/classes/${id}`, body) : api.post<SchoolClass>("/admin/classes", body),
    [academicKeys.classes],
  );
}

export function useDeleteClass() {
  return useAdminMutation((id: string) => api.delete<null>(`/admin/classes/${id}`), [academicKeys.classes]);
}

export function useSetHomeroom() {
  return useAdminMutation(
    ({ classId, teacherId }: { classId: string; teacherId: string | null }) =>
      api.put<SchoolClass>(`/admin/classes/${classId}/homeroom`, { teacher_id: teacherId }),
    [academicKeys.classes],
  );
}

export interface NewTeachingAssignment {
  semester_id: string;
  class_id: string;
  subject_id: string;
  teacher_id: string;
}

export function useSaveTeachingAssignment() {
  return useAdminMutation(
    (input: { id: string; teacher_id: string } | NewTeachingAssignment) =>
      "id" in input
        ? api.put<TeachingAssignment>(`/admin/teaching-assignments/${input.id}`, {
            teacher_id: input.teacher_id,
          })
        : api.post<TeachingAssignment>("/admin/teaching-assignments", input),
    [academicKeys.teaching],
  );
}

export function useDeleteTeachingAssignment() {
  return useAdminMutation(
    (id: string) => api.delete<null>(`/admin/teaching-assignments/${id}`),
    [academicKeys.teaching],
  );
}
