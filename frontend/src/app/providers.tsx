import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { type ReactNode, useEffect, useState } from "react";

import { flushAnswers } from "../features/quiz/lib/answer-queue";
import { flushExamEvents } from "../features/quiz/lib/exam-events";
import { ApiError } from "../shared/api/client";
import { useBranding } from "../shared/hooks/use-branding";

function shouldRetry(failureCount: number, error: unknown): boolean {
  if (error instanceof ApiError && error.status < 500 && error.status !== 429) {
    return false;
  }
  return failureCount < 2;
}

function BrandingEffect() {
  useBranding();
  return null;
}

function OnlineSync() {
  useEffect(() => {
    const sync = () => {
      void flushAnswers();
      void flushExamEvents();
    };
    window.addEventListener("online", sync);
    sync();
    return () => window.removeEventListener("online", sync);
  }, []);
  return null;
}

export function Providers({ children }: { children: ReactNode }) {
  const [client] = useState(
    () =>
      new QueryClient({ defaultOptions: { queries: { retry: shouldRetry, refetchOnWindowFocus: false } } }),
  );
  return (
    <QueryClientProvider client={client}>
      <BrandingEffect />
      <OnlineSync />
      {children}
    </QueryClientProvider>
  );
}
