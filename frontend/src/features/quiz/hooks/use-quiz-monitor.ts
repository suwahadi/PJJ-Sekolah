import { useEffect, useState } from "react";

import type { Attempt } from "../../../shared/api/types";

export function useQuizMonitor(quizId: string, initial: Attempt[] | undefined) {
  const [live, setLive] = useState<Attempt[] | null>(null);
  const [connected, setConnected] = useState(false);

  useEffect(() => {
    const source = new EventSource(`/api/v1/quizzes/${quizId}/monitor`);
    const onAttempts = (event: MessageEvent<string>) => {
      setLive(JSON.parse(event.data) as Attempt[]);
      setConnected(true);
    };
    source.addEventListener("attempts", onAttempts);
    source.addEventListener("open", () => setConnected(true));
    source.addEventListener("error", () => setConnected(false));
    return () => source.close();
  }, [quizId]);

  return { attempts: live ?? initial ?? [], connected };
}
