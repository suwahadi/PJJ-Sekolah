import type { AttendanceStatus } from "../../../shared/api/types";
import type { MessageKey } from "../../../shared/lib/i18n";
import type { Tone } from "../../../shared/ui/surface";

export const attendanceLabel: Record<AttendanceStatus, MessageKey> = {
  present: "attendance.status_present",
  excused: "attendance.status_excused",
  sick: "attendance.status_sick",
  absent: "attendance.status_absent",
};

export const attendanceTone: Record<AttendanceStatus, Tone> = {
  present: "ok",
  excused: "info",
  sick: "warn",
  absent: "danger",
};
