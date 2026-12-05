import { useEffect } from "react";

import { serverNow } from "../lib/server-clock";

const MAX_TIMER_MS = 2_147_483_647;
const SETTLE_MS = 1_000;

export function useRefetchAt(moments: (string | null | undefined)[], refetch: () => unknown) {
  const key = moments.filter(Boolean).join("|");
  useEffect(() => {
    const now = serverNow();
    const delays = key
      .split("|")
      .filter(Boolean)
      .map((iso) => Date.parse(iso) - now)
      .filter((delay) => delay > 0 && delay < MAX_TIMER_MS - SETTLE_MS);
    const timers = delays.map((delay) => window.setTimeout(() => void refetch(), delay + SETTLE_MS));
    return () => {
      for (const timer of timers) {
        window.clearTimeout(timer);
      }
    };
  }, [key, refetch]);
}
