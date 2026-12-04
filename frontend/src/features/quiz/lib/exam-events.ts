import { ApiError, NetworkError, api } from "../../../shared/api/client";
import { EVENT_STORE, allRecords, deleteRecord, putRecord } from "../../../shared/lib/idb";

export type ExamEventType =
  | "visibility_hidden"
  | "window_blur"
  | "page_hide"
  | "fullscreen_exit"
  | "copy_attempt"
  | "paste_attempt"
  | "context_menu"
  | "devtools_suspected"
  | "second_tab";

export interface ExamEventResponse {
  violation_count: number;
  violation_limit: number;
  status: string;
}

interface PendingEvent {
  key: string;
  attemptId: string;
  type: ExamEventType;
  clientMeta: Record<string, string | number | boolean>;
}

export async function reportExamEvent(
  attemptId: string,
  type: ExamEventType,
  clientMeta: Record<string, string | number | boolean> = {},
): Promise<ExamEventResponse | null> {
  const pending: PendingEvent = { key: crypto.randomUUID(), attemptId, type, clientMeta };
  try {
    return await send(pending);
  } catch (error) {
    if (error instanceof NetworkError || (error instanceof ApiError && error.status >= 500)) {
      await putRecord(EVENT_STORE, pending);
      return null;
    }
    throw error;
  }
}

function send(event: PendingEvent): Promise<ExamEventResponse> {
  return api.post<ExamEventResponse>(
    `/attempts/${event.attemptId}/events`,
    { type: event.type, client_meta: { ...event.clientMeta, queued: true } },
    event.key,
  );
}

export async function flushExamEvents(): Promise<void> {
  for (const event of await allRecords<PendingEvent>(EVENT_STORE)) {
    try {
      await send(event);
      await deleteRecord(EVENT_STORE, event.key);
    } catch (error) {
      if (error instanceof NetworkError) {
        return;
      }
      await deleteRecord(EVENT_STORE, event.key);
    }
  }
}
