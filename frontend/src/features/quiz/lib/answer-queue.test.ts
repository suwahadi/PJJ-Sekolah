import { beforeEach, describe, expect, it } from "vitest";

import { ApiError, NetworkError } from "../../../shared/api/client";
import { closeDatabaseForTests } from "../../../shared/lib/idb";
import { type PendingAnswer, pendingCount, queueAnswer, saveAnswer } from "./answer-queue";

beforeEach(async () => {
  await closeDatabaseForTests();
  await new Promise<void>((resolve) => {
    const req = indexedDB.deleteDatabase("pjj");
    req.onsuccess = () => resolve();
    req.onerror = () => resolve();
  });
});

describe("answer queue", () => {
  it("keeps answers queued while offline and sends them once online", async () => {
    const sent: PendingAnswer[] = [];
    let online = false;
    const send = async (answer: PendingAnswer) => {
      if (!online) {
        throw new NetworkError("offline");
      }
      sent.push(answer);
    };
    const offline = await saveAnswer("attempt-1", "item-1", { option_id: "a", revision: 1 }, send);
    expect(offline.remaining).toBe(1);
    expect(await pendingCount("attempt-1")).toBe(1);

    online = true;
    const flushed = await saveAnswer("attempt-1", "item-2", { option_id: "b", revision: 2 }, send);
    expect(flushed.sent).toBe(2);
    expect(await pendingCount("attempt-1")).toBe(0);
    expect(sent.map((a) => a.itemId)).toEqual(["item-1", "item-2"]);
  });

  it("keeps only the latest answer per question with a fresh idempotency key", async () => {
    const first = await queueAnswer("attempt-1", "item-1", { option_id: "a", revision: 1 });
    const second = await queueAnswer("attempt-1", "item-1", { option_id: "b", revision: 2 });
    expect(second.idempotencyKey).not.toBe(first.idempotencyKey);
    expect(await pendingCount("attempt-1")).toBe(1);
  });

  it("drops answers the server permanently rejects", async () => {
    const send = async () => {
      throw new ApiError(409, "quiz.attempt_closed", "closed");
    };
    const result = await saveAnswer("attempt-1", "item-1", { option_id: "a", revision: 1 }, send);
    expect(result.rejected).toHaveLength(1);
    expect(result.rejected[0]?.code).toBe("quiz.attempt_closed");
    expect(await pendingCount("attempt-1")).toBe(0);
  });

  it("keeps answers in memory when IndexedDB cannot open", async () => {
    const original = globalThis.indexedDB;
    Object.defineProperty(globalThis, "indexedDB", { value: undefined, configurable: true });
    try {
      const result = await saveAnswer("attempt-2", "item-1", { option_id: "a", revision: 1 }, async () => {
        throw new NetworkError("offline");
      });
      expect(result.remaining).toBe(1);
      expect(await pendingCount("attempt-2")).toBe(1);
    } finally {
      Object.defineProperty(globalThis, "indexedDB", { value: original, configurable: true });
    }
  });
});
