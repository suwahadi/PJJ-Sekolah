import type { Meeting } from "../../../shared/api/types";
import { MeetingState } from "./meeting-state";

export function MeetingTeacherPanel({ meeting }: { meeting: Meeting }) {
  return <MeetingState meeting={meeting} />;
}
