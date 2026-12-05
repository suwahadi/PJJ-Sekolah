import { ApiError, NetworkError, request } from "../../../shared/api/client";
import type { ExamEventResult, ExamEventType } from "../../../shared/api/types";
import { EVENT_STORE, allRecords, deleteRecord, putRecord } from "../../../shared/lib/idb";

type Meta = Record<string, string | number | boolean>;

interface PendingEvent {
  key: string;
  attemptId: string;
  type: ExamEventType;
  meta: Meta;
}

function isRetryable(error: unknown): boolean {
  return (
    error instanceof NetworkError ||
    (error instanceof ApiError && (error.status === 408 || error.status === 429 || error.status >= 500))
  );
}

export async function reportExamEvent(
  attemptId: string,
  type: ExamEventType,
  meta: Meta = {},
  keepalive = false,
): Promise<ExamEventResult | null> {
  const pending: PendingEvent = { key: crypto.randomUUID(), attemptId, type, meta };
  try {
    return await send(pending, keepalive);
  } catch (error) {
    if (isRetryable(error)) {
      await putRecord(EVENT_STORE, { ...pending, meta: { ...meta, queued: true } }).catch(() => undefined);
    }
    return null;
  }
}

async function send(event: PendingEvent, keepalive = false): Promise<ExamEventResult> {
  const response = await request<ExamEventResult>("POST", `/attempts/${event.attemptId}/events`, {
    body: { type: event.type, meta: event.meta },
    keepalive,
  });
  return response.data;
}

export async function flushExamEvents(): Promise<void> {
  for (const event of await allRecords<PendingEvent>(EVENT_STORE)) {
    try {
      await send(event);
      await deleteRecord(EVENT_STORE, event.key);
    } catch (error) {
      if (isRetryable(error)) {
        return;
      }
      await deleteRecord(EVENT_STORE, event.key);
    }
  }
}
