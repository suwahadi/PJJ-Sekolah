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

export function useAttemptAnswers(attemptId: string, items: AttemptItem[]) {
  const [answers, setAnswers] = useState<Record<string, LocalAnswer>>(() => initialAnswers(items));
  const [saveState, setSaveState] = useState<SaveState>("idle");
  const [savedAt, setSavedAt] = useState<number | null>(null);
  const [pending, setPending] = useState(0);
  const answersRef = useRef(answers);
  const timers = useRef<Record<string, number>>({});

  useEffect(() => {
    answersRef.current = answers;
  }, [answers]);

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
    setSaveState("saving");
    const result = await flushAnswers();
    const remaining = (await pendingAnswers(attemptId)).length;
    setPending(remaining);
    if (remaining === 0) {
      setSaveState("saved");
      setSavedAt(serverNow());
    } else {
      setSaveState("pending");
    }
    return result;
  }, [attemptId]);

  useEffect(() => {
    const onOnline = () => void flush();
    window.addEventListener("online", onOnline);
    return () => window.removeEventListener("online", onOnline);
  }, [flush]);

  useEffect(() => {
    const pendingTimers = timers.current;
    return () => {
      for (const timer of Object.values(pendingTimers)) {
        window.clearTimeout(timer);
      }
    };
  }, []);

  const persist = useCallback(
    async (itemId: string, answer: LocalAnswer) => {
      await queueAnswer(attemptId, itemId, {
        option_id: answer.optionId,
        essay_text: answer.essayText,
        revision: answer.revision,
      });
      await flush();
    },
    [attemptId, flush],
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
      window.clearTimeout(timers.current[itemId]);
      if (debounce) {
        setSaveState("saving");
        timers.current[itemId] = window.setTimeout(() => void persist(itemId, next), ESSAY_DEBOUNCE_MS);
      } else {
        void persist(itemId, next);
      }
    },
    [persist],
  );

  const settle = useCallback(async () => {
    const waiting = Object.entries(timers.current);
    for (const [itemId, timer] of waiting) {
      window.clearTimeout(timer);
      const answer = answersRef.current[itemId];
      if (answer) {
        await queueAnswer(attemptId, itemId, {
          option_id: answer.optionId,
          essay_text: answer.essayText,
          revision: answer.revision,
        });
      }
    }
    timers.current = {};
    await flush();
    return (await pendingAnswers(attemptId)).length;
  }, [attemptId, flush]);

  return { answers, update, saveState, savedAt, pending, settle };
}
