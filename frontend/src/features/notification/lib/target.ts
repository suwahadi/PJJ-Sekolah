import { ApiError, api } from "../../../shared/api/client";
import type { AppNotification } from "../../../shared/api/types";

interface SubmissionRef {
  assignment_id: string;
}

interface SessionRef {
  meeting_id: string;
}

async function gradeTarget(entityId: string): Promise<string> {
  try {
    const submission = await api.get<SubmissionRef>(`/submissions/${entityId}`);
    return `/assignments/${submission.assignment_id}`;
  } catch (error) {
    if (error instanceof ApiError && error.status === 404) {
      return `/attempts/${entityId}`;
    }
    throw error;
  }
}

export async function notificationTarget(notification: AppNotification): Promise<string> {
  switch (notification.type) {
    case "material_published":
      return `/meetings/${notification.entity_id}`;
    case "assignment_published":
    case "assignment_due":
      return `/assignments/${notification.entity_id}`;
    case "grade_released":
      return gradeTarget(notification.entity_id);
    case "attendance_opened": {
      const session = await api.get<SessionRef>(`/attendance-sessions/${notification.entity_id}`);
      return `/meetings/${session.meeting_id}`;
    }
    case "announcement":
      return `/announcements/${notification.entity_id}`;
    case "backup_failed":
    case "backup_reminder":
      return "/admin/backups";
  }
}
