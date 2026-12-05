import { ApiError, NetworkError, api } from "../../../shared/api/client";
import { ANSWER_STORE, allRecords, deleteRecord, putRecord } from "../../../shared/lib/idb";

export interface AnswerBody {
  option_id?: string | null;
  essay_text?: string | null;
  revision: number;
}

export interface PendingAnswer {
  key: string;
  attemptId: string;
  itemId: string;
  idempotencyKey: string;
  body: AnswerBody;
  queuedAt: number;
}

export type SendAnswer = (answer: PendingAnswer) => Promise<unknown>;

const defaultSend: SendAnswer = (answer) =>
  api.put(`/attempts/${answer.attemptId}/answers/${answer.itemId}`, answer.body, answer.idempotencyKey);

function isRetryable(error: unknown): boolean {
  if (error instanceof NetworkError) {
    return true;
  }
  return error instanceof ApiError && (error.status === 429 || error.status === 408 || error.status >= 500);
}

export async function queueAnswer(
  attemptId: string,
  itemId: string,
  body: AnswerBody,
): Promise<PendingAnswer> {
  const pending: PendingAnswer = {
    key: `${attemptId}:${itemId}`,
    attemptId,
    itemId,
    idempotencyKey: crypto.randomUUID(),
    body,
    queuedAt: Date.now(),
  };
  await putRecord(ANSWER_STORE, pending);
  return pending;
}

export interface RejectedAnswer extends PendingAnswer {
  code: string;
}

export interface FlushResult {
  sent: number;
  rejected: RejectedAnswer[];
  remaining: number;
}

let flushing: Promise<FlushResult> | null = null;

export function flushAnswers(send: SendAnswer = defaultSend): Promise<FlushResult> {
  if (!flushing) {
    flushing = runFlush(send).finally(() => {
      flushing = null;
    });
  }
  return flushing;
}

async function runFlush(send: SendAnswer): Promise<FlushResult> {
  const queue = (await allRecords<PendingAnswer>(ANSWER_STORE)).sort((a, b) => a.queuedAt - b.queuedAt);
  const result: FlushResult = { sent: 0, rejected: [], remaining: 0 };
  for (const [index, answer] of queue.entries()) {
    try {
      await send(answer);
      await removeIfUnchanged(answer);
      result.sent += 1;
    } catch (error) {
      if (isRetryable(error)) {
        result.remaining = queue.length - index;
        return result;
      }
      await removeIfUnchanged(answer);
      result.rejected.push({ ...answer, code: error instanceof ApiError ? error.code : "common.internal" });
    }
  }
  return result;
}

async function removeIfUnchanged(answer: PendingAnswer): Promise<void> {
  const current = (await allRecords<PendingAnswer>(ANSWER_STORE)).find((item) => item.key === answer.key);
  if (current?.idempotencyKey === answer.idempotencyKey) {
    await deleteRecord(ANSWER_STORE, answer.key);
  }
}

export async function pendingCount(attemptId: string): Promise<number> {
  return (await pendingAnswers(attemptId)).length;
}

export async function pendingAnswers(attemptId: string): Promise<PendingAnswer[]> {
  const queue = await allRecords<PendingAnswer>(ANSWER_STORE);
  return queue.filter((item) => item.attemptId === attemptId);
}

export async function saveAnswer(
  attemptId: string,
  itemId: string,
  body: AnswerBody,
  send: SendAnswer = defaultSend,
): Promise<FlushResult> {
  await queueAnswer(attemptId, itemId, body);
  return flushAnswers(send);
}
