import type { MessageKey } from "../../../shared/lib/i18n";

const labels: Record<string, MessageKey> = {
  started: "quiz.timeline_started",
  submitted: "quiz.timeline_submitted",
  answer_saved: "quiz.timeline_answer_saved",
  visibility_hidden: "quiz.timeline_visibility_hidden",
  blur: "quiz.timeline_blur",
  pagehide: "quiz.timeline_pagehide",
  fullscreen_exit: "quiz.timeline_fullscreen_exit",
  copy: "quiz.timeline_copy",
  paste: "quiz.timeline_paste",
  context_menu: "quiz.timeline_context_menu",
  devtools: "quiz.timeline_devtools",
  multiple_tabs: "quiz.timeline_multiple_tabs",
  session_conflict: "quiz.timeline_session_conflict",
  unlocked: "quiz.timeline_unlocked",
  extended: "quiz.timeline_extended",
  reset: "quiz.timeline_reset",
};

export function timelineLabel(type: string): MessageKey {
  return labels[type] ?? "quiz.timeline_other";
}
