import { type ReactNode, Suspense } from "react";

import { Loading } from "../shared/ui/feedback";

export function Suspended({ children }: { children: ReactNode }) {
  return (
    <Suspense
      fallback={
        <div className="grid min-h-dvh place-items-center">
          <Loading />
        </div>
      }
    >
      {children}
    </Suspense>
  );
}
