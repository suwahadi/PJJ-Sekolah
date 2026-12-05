import { useEffect, useRef, useState } from "react";

import type { ExamEventResult, ExamEventType } from "../../../shared/api/types";
import { reportExamEvent } from "../lib/exam-events";

const DEVTOOLS_GAP_PX = 160;
const DEVTOOLS_POLL_MS = 2000;

export interface ExamGuardOptions {
  attemptId: string;
  enabled: boolean;
  requireFullscreen: boolean;
  blockCopy: boolean;
  detectDevtools: boolean;
  onReport?: (response: ExamEventResult) => void;
}

export interface ExamGuardState {
  otherTabActive: boolean;
  fullscreenSupported: boolean;
  requestFullscreen: () => Promise<void>;
}

function fullscreenAvailable(): boolean {
  return typeof document.documentElement.requestFullscreen === "function" && document.fullscreenEnabled;
}

export function useExamGuard(options: ExamGuardOptions): ExamGuardState {
  const { attemptId, enabled, requireFullscreen, blockCopy, detectDevtools, onReport } = options;
  const [otherTabActive, setOtherTabActive] = useState(false);
  const reportRef = useRef(onReport);

  useEffect(() => {
    reportRef.current = onReport;
  }, [onReport]);

  useEffect(() => {
    if (!enabled) {
      return undefined;
    }
    let lastReported = 0;
    const report = (type: ExamEventType, meta: Record<string, string | number | boolean> = {}) => {
      const now = Date.now();
      if (type !== "copy" && type !== "paste" && type !== "context_menu" && now - lastReported < 1000) {
        return;
      }
      lastReported = now;
      const keepalive = type === "pagehide" || type === "visibility_hidden";
      void reportExamEvent(attemptId, type, meta, keepalive).then((response) => {
        if (response) {
          reportRef.current?.(response);
        }
      });
    };
    const onVisibility = () => {
      if (document.visibilityState === "hidden") {
        report("visibility_hidden");
      }
    };
    const onBlur = () => report("blur");
    const onPageHide = () => report("pagehide");
    const onFullscreen = () => {
      if (requireFullscreen && !document.fullscreenElement) {
        report("fullscreen_exit");
      }
    };
    const block = (type: ExamEventType) => (event: Event) => {
      if (blockCopy) {
        event.preventDefault();
      }
      report(type);
    };
    const onCopy = block("copy");
    const onCut = block("copy");
    const onPaste = block("paste");
    const onContextMenu = block("context_menu");
    const onSelectStart = (event: Event) => {
      if (blockCopy) {
        event.preventDefault();
      }
    };

    document.addEventListener("visibilitychange", onVisibility);
    window.addEventListener("blur", onBlur);
    window.addEventListener("pagehide", onPageHide);
    document.addEventListener("fullscreenchange", onFullscreen);
    document.addEventListener("copy", onCopy);
    document.addEventListener("cut", onCut);
    document.addEventListener("paste", onPaste);
    document.addEventListener("contextmenu", onContextMenu);
    document.addEventListener("selectstart", onSelectStart);

    let devtoolsFlagged = false;
    const devtoolsTimer = window.setInterval(() => {
      if (!detectDevtools) {
        return;
      }
      const gap = Math.max(window.outerWidth - window.innerWidth, window.outerHeight - window.innerHeight);
      const suspected = gap > DEVTOOLS_GAP_PX;
      if (suspected && !devtoolsFlagged) {
        report("devtools", { gap });
      }
      devtoolsFlagged = suspected;
    }, DEVTOOLS_POLL_MS);

    const channel =
      typeof BroadcastChannel === "function" ? new BroadcastChannel(`pjj-exam-${attemptId}`) : null;
    if (channel) {
      channel.onmessage = (message: MessageEvent<string>) => {
        if (message.data === "hello") {
          channel.postMessage("taken");
        } else if (message.data === "taken") {
          setOtherTabActive(true);
          report("multiple_tabs");
        }
      };
      channel.postMessage("hello");
    }

    return () => {
      document.removeEventListener("visibilitychange", onVisibility);
      window.removeEventListener("blur", onBlur);
      window.removeEventListener("pagehide", onPageHide);
      document.removeEventListener("fullscreenchange", onFullscreen);
      document.removeEventListener("copy", onCopy);
      document.removeEventListener("cut", onCut);
      document.removeEventListener("paste", onPaste);
      document.removeEventListener("contextmenu", onContextMenu);
      document.removeEventListener("selectstart", onSelectStart);
      window.clearInterval(devtoolsTimer);
      channel?.close();
    };
  }, [attemptId, enabled, requireFullscreen, blockCopy, detectDevtools]);

  return {
    otherTabActive,
    fullscreenSupported: fullscreenAvailable(),
    requestFullscreen: async () => {
      if (requireFullscreen && fullscreenAvailable() && !document.fullscreenElement) {
        await document.documentElement.requestFullscreen({ navigationUI: "hide" });
      }
    },
  };
}
