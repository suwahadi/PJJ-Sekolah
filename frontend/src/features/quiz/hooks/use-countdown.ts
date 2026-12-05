import { useEffect, useRef, useState } from "react";

import { remainingMs } from "../../../shared/lib/server-clock";

const TICK_MS = 1000;

export function useCountdown(deadlineIso: string, active: boolean, onExpire?: () => void): number {
  const [remaining, setRemaining] = useState(() => remainingMs(deadlineIso));
  const expireRef = useRef(onExpire);

  useEffect(() => {
    expireRef.current = onExpire;
  }, [onExpire]);

  useEffect(() => {
    if (!active) {
      return undefined;
    }
    let expired = false;
    const tick = () => {
      const left = remainingMs(deadlineIso);
      setRemaining(left);
      if (left === 0 && !expired) {
        expired = true;
        expireRef.current?.();
      }
    };
    const timer = window.setInterval(tick, TICK_MS);
    const first = window.setTimeout(tick, 0);
    return () => {
      window.clearInterval(timer);
      window.clearTimeout(first);
    };
  }, [deadlineIso, active]);

  return remaining;
}

export function formatClock(ms: number): string {
  const total = Math.ceil(ms / 1000);
  const hours = Math.floor(total / 3600);
  const minutes = Math.floor((total % 3600) / 60);
  const seconds = total % 60;
  const pad = (value: number) => String(value).padStart(2, "0");
  return hours > 0 ? `${hours}:${pad(minutes)}:${pad(seconds)}` : `${pad(minutes)}:${pad(seconds)}`;
}
