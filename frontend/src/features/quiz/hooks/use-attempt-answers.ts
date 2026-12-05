import { useCallback, useEffect, useRef, useState } from "react";

import type { AttemptItem } from "../../../shared/api/types";
import { serverNow } from "../../../shared/lib/server-clock";
import { flushAnswers, pendingAnswers, queueAnswer } from "../lib/answer-queue";

export interface LocalAnswer {
  optionId: string | null;
  essayText: string | null;
  revision: number;
}

export type SaveState = "idle" | "saving" | "saved" | "pending";

const ESSAY_DEBOUNCE_MS = 800;
const RETRY_BASE_MS = 2_000;
const RETRY_MAX_MS = 60_000;
const CLOSED_CODES = new Set(["quiz.attempt_closed", "quiz.attempt_locked", "quiz.attempt_reset"]);

function initialAnswers(items: AttemptItem[]): Record<string, LocalAnswer> {
  const result: Record<string, LocalAnswer> = {};
  for (const item of items) {
    if (item.answer) {
      result[item.id] = {
        optionId: item.answer.option_id,
        essayText: item.answer.essay_text,
        revision: item.answer.revision,
      };
    }
  }
  return result;
}

export function isAnswered(answer: LocalAnswer | undefined): boolean {
  return Boolean(answer && (answer.optionId || answer.essayText?.trim()));
}

export function useAttemptAnswers(attemptId: string, items: AttemptItem[], onClosed?: () => void) {
  const [answers, setAnswers] = useState<Record<string, LocalAnswer>>(() => initialAnswers(items));
  const [saveState, setSaveState] = useState<SaveState>("idle");
  const [savedAt, setSavedAt] = useState<number | null>(null);
  const [pending, setPending] = useState(0);
  const [rejected, setRejected] = useState(0);
  const answersRef = useRef(answers);
  const closedRef = useRef(onClosed);
  const flushTimer = useRef<number | undefined>(undefined);
  const retryTimer = useRef<number | undefined>(undefined);
  const retryDelay = useRef(RETRY_BASE_MS);
  const flushRef = useRef<() => Promise<unknown>>(() => Promise.resolve());

  useEffect(() => {
    answersRef.current = answers;
  }, [answers]);

  useEffect(() => {
    closedRef.current = onClosed;
  }, [onClosed]);

  useEffect(() => {
    void pendingAnswers(attemptId).then((queued) => {
      if (queued.length === 0) {
        return;
      }
      setPending(queued.length);
      setAnswers((current) => {
        const next = { ...current };
        for (const entry of queued) {
          const known = next[entry.itemId];
          if (!known || known.revision < entry.body.revision) {
            next[entry.itemId] = {
              optionId: entry.body.option_id ?? null,
              essayText: entry.body.essay_text ?? null,
              revision: entry.body.revision,
            };
          }
        }
        return next;
      });
    });
  }, [attemptId]);

  const flush = useCallback(async () => {
    window.clearTimeout(flushTimer.current);
    window.clearTimeout(retryTimer.current);
    setSaveState("saving");
    const result = await flushAnswers();
    const own = result.rejected.filter((answer) => answer.attemptId === attemptId);
    if (own.length > 0) {
      setRejected((count) => count + own.length);
      if (own.some((answer) => CLOSED_CODES.has(answer.code))) {
        closedRef.current?.();
      }
    }
    const remaining = (await pendingAnswers(attemptId)).length;
    setPending(remaining);
    if (remaining === 0) {
      retryDelay.current = RETRY_BASE_MS;
      setSaveState(own.length > 0 ? "idle" : "saved");
      if (own.length === 0) {
        setSavedAt(serverNow());
      }
    } else {
      setSaveState("pending");
      if (navigator.onLine) {
        const delay = retryDelay.current;
        retryDelay.current = Math.min(delay * 2, RETRY_MAX_MS);
        retryTimer.current = window.setTimeout(() => void flushRef.current(), delay);
      }
    }
    return result;
  }, [attemptId]);

  useEffect(() => {
    flushRef.current = flush;
  }, [flush]);

  useEffect(() => {
    const onOnline = () => {
      retryDelay.current = RETRY_BASE_MS;
      void flush();
    };
    const onHide = () => {
      if (document.visibilityState === "hidden") {
        void flush();
      }
    };
    const onPageHide = () => void flush();
    window.addEventListener("online", onOnline);
    window.addEventListener("pagehide", onPageHide);
    document.addEventListener("visibilitychange", onHide);
    return () => {
      window.removeEventListener("online", onOnline);
      window.removeEventListener("pagehide", onPageHide);
      document.removeEventListener("visibilitychange", onHide);
    };
  }, [flush]);

  useEffect(
    () => () => {
      window.clearTimeout(flushTimer.current);
      window.clearTimeout(retryTimer.current);
      void flushAnswers();
    },
    [],
  );

  const update = useCallback(
    (itemId: string, change: Partial<Pick<LocalAnswer, "optionId" | "essayText">>, debounce = false) => {
      const previous = answersRef.current[itemId];
      const next: LocalAnswer = {
        optionId: previous?.optionId ?? null,
        essayText: previous?.essayText ?? null,
        ...change,
        revision: (previous?.revision ?? 0) + 1,
      };
      answersRef.current = { ...answersRef.current, [itemId]: next };
      setAnswers(answersRef.current);
      setSaveState("saving");
      const queued = queueAnswer(attemptId, itemId, {
        option_id: next.optionId,
        essay_text: next.essayText,
        revision: next.revision,
      });
      window.clearTimeout(flushTimer.current);
      if (debounce) {
        flushTimer.current = window.setTimeout(() => void queued.then(flush), ESSAY_DEBOUNCE_MS);
      } else {
        void queued.then(flush);
      }
    },
    [attemptId, flush],
  );

  const settle = useCallback(async () => {
    window.clearTimeout(flushTimer.current);
    await flush();
    return (await pendingAnswers(attemptId)).length;
  }, [attemptId, flush]);

  const dismissRejected = useCallback(() => setRejected(0), []);

  return { answers, update, saveState, savedAt, pending, rejected, dismissRejected, settle };
}
