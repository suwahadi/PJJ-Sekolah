import { useEffect, useState } from "react";

const MINUTE_MS = 60_000;

export function useMinuteTick() {
  const [tick, setTick] = useState(0);
  useEffect(() => {
    const timer = window.setInterval(() => setTick((value) => value + 1), MINUTE_MS);
    return () => window.clearInterval(timer);
  }, []);
  return tick;
}
