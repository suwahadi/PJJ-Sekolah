import type { StudentGrade } from "../../../shared/api/types";

export function hasGrades(row: StudentGrade): boolean {
  return row.assignment_count + row.quiz_count + row.attendance_count > 0;
}
