import { useOutletContext } from "react-router";

import type { Classroom } from "../../../shared/api/types";

export interface ClassroomContext {
  classroom: Classroom;
}

export function useClassroomContext(): ClassroomContext {
  return useOutletContext<ClassroomContext>();
}
