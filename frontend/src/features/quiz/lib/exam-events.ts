import { ApiError, NetworkError, api } from "../../../shared/api/client";
import type { ExamEventResult, ExamEventType } from "../../../shared/api/types";
import { EVENT_STORE, allRecords, deleteRecord, putRecord } from "../../../shared/lib/idb";

type Meta = Record<string, string | number | boolean>;

interface PendingEvent {
  key: string;
  attemptId: string;
  type: ExamEventType;
  meta: Meta;
}

export async function reportExamEvent(
  attemptId: string,
  type: ExamEventType,
  meta: Meta = {},
): Promise<ExamEventResult | null> {
  const pending: PendingEvent = { key: crypto.randomUUID(), attemptId, type, meta };
  try {
    return await send(pending);
  } catch (error) {
    if (error instanceof NetworkError || (error instanceof ApiError && error.status >= 500)) {
      await putRecord(EVENT_STORE, { ...pending, meta: { ...meta, queued: true } });
      return null;
    }
    throw error;
  }
}

function send(event: PendingEvent): Promise<ExamEventResult> {
  return api.post<ExamEventResult>(`/attempts/${event.attemptId}/events`, {
    type: event.type,
    meta: event.meta,
  });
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
