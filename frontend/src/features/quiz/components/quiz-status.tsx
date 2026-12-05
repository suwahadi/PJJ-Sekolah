import type { Quiz } from "../../../shared/api/types";
import { formatNumber, formatShortDate } from "../../../shared/lib/format";
import { t } from "../../../shared/lib/i18n";
import { serverNow } from "../../../shared/lib/server-clock";
import { Badge } from "../../../shared/ui/surface";

export type QuizPhase = "draft" | "upcoming" | "open" | "closed";

export function quizPhase(quiz: Pick<Quiz, "status" | "is_open" | "opens_at">): QuizPhase {
  if (quiz.status === "draft") {
    return "draft";
  }
  if (quiz.is_open) {
    return "open";
  }
  return Date.parse(quiz.opens_at) > serverNow() ? "upcoming" : "closed";
}

export function QuizPhaseBadge({ quiz }: { quiz: Quiz }) {
  const phase = quizPhase(quiz);
  if (phase === "draft") {
    return <Badge tone="neutral">{t("publish.draft")}</Badge>;
  }
  if (phase === "open") {
    return (
      <Badge tone="ok">
        <span aria-hidden="true" className="size-2 rounded-full bg-ok" />
        {t("quiz.phase_open")}
      </Badge>
    );
  }
  if (phase === "upcoming") {
    return <Badge tone="info">{t("quiz.phase_upcoming", { date: formatShortDate(quiz.opens_at) })}</Badge>;
  }
  return <Badge tone="neutral">{t("quiz.phase_closed")}</Badge>;
}

export function StudentQuizBadge({ quiz }: { quiz: Quiz }) {
  if (quiz.my_best_score !== undefined && quiz.my_best_score !== null) {
    return <Badge tone="ok">{t("quiz.best_score", { score: formatNumber(quiz.my_best_score, 1) })}</Badge>;
  }
  if ((quiz.my_attempt_count ?? 0) > 0) {
    return <Badge tone="info">{t("quiz.attempted", { count: quiz.my_attempt_count ?? 0 })}</Badge>;
  }
  return <QuizPhaseBadge quiz={quiz} />;
}
