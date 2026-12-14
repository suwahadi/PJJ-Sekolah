import { useState } from "react";
import { useNavigate } from "react-router";

import type { Attempt, EssayAnswer, Quiz } from "../../../shared/api/types";
import { cn } from "../../../shared/lib/cn";
import { errorMessage } from "../../../shared/lib/errors";
import { formatNumber, formatTime } from "../../../shared/lib/format";
import { t } from "../../../shared/lib/i18n";
import { Button, ButtonLink } from "../../../shared/ui/button";
import { EmptyState, QueryView } from "../../../shared/ui/feedback";
import { TextField } from "../../../shared/ui/field";
import { numberOrUndefined } from "../../../shared/ui/form";
import { ConfirmDialog, Segmented } from "../../../shared/ui/layout";
import { Alert, Badge, Card, CardTitle, Stat, type Tone } from "../../../shared/ui/surface";
import {
  type ProctorAction,
  useDeleteQuiz,
  useEssays,
  useQuizAnalysis,
  useQuizAttempts,
  useScoreEssay,
} from "../api/quizzes";
import { useQuizMonitor } from "../hooks/use-quiz-monitor";
import { ProctorDialog, TimelineDialog } from "./proctor-dialogs";
import { QuizPhaseBadge } from "./quiz-status";

type Section = "monitor" | "essays" | "analysis";

const statusTone: Record<Attempt["status"], Tone> = {
  in_progress: "info",
  locked: "danger",
  submitted: "ok",
  void: "neutral",
};

function AttemptRow({
  attempt,
  onAction,
  onTimeline,
}: {
  attempt: Attempt;
  onAction: (action: ProctorAction) => void;
  onTimeline: () => void;
}) {
  return (
    <li className="flex flex-col gap-3 py-3 sm:flex-row sm:items-center">
      <div className="min-w-0 flex-1">
        <p className="font-semibold">
          {attempt.student_name}
          <span className="ml-2 text-sm font-normal text-muted">
            {t("quiz.attempt_short", { number: attempt.attempt_no })}
          </span>
        </p>
        <p className="text-sm text-muted">
          {t("quiz.answered_of", { count: attempt.answered_count ?? 0, total: attempt.item_count ?? 0 })} ·{" "}
          {t("quiz.violations", { count: attempt.violation_count })}
          {attempt.status === "in_progress"
            ? ` · ${t("quiz.deadline_at", { time: formatTime(attempt.deadline_at) })}`
            : ""}
        </p>
      </div>
      <div className="flex flex-col gap-2 sm:flex-row sm:flex-wrap sm:items-center">
        <div className="flex flex-wrap items-center gap-2">
          {attempt.score !== null && <Badge tone="brand">{formatNumber(attempt.score, 1)}</Badge>}
          {attempt.needs_review && <Badge tone="warn">{t("quiz.needs_review_short")}</Badge>}
          <Badge tone={statusTone[attempt.status]}>{t(`quiz.attempt_status_${attempt.status}`)}</Badge>
        </div>
        <div className="grid grid-cols-2 gap-2 sm:flex sm:flex-wrap">
          {attempt.status === "locked" && (
            <Button size="sm" variant="accent" icon="unlock" onClick={() => onAction("unlock")}>
              {t("quiz.unlock")}
            </Button>
          )}
          {attempt.status === "in_progress" && (
            <Button size="sm" icon="clock" onClick={() => onAction("extend")}>
              {t("quiz.extend")}
            </Button>
          )}
          {attempt.status !== "void" && (
            <Button size="sm" variant="ghost" icon="refresh" onClick={() => onAction("reset")}>
              {t("quiz.reset")}
            </Button>
          )}
          <Button size="sm" variant="ghost" icon="list" onClick={onTimeline}>
            {t("quiz.timeline")}
          </Button>
        </div>
      </div>
    </li>
  );
}

function Monitor({ quiz }: { quiz: Quiz }) {
  const initial = useQuizAttempts(quiz.id);
  const { attempts, connected } = useQuizMonitor(quiz.id, initial.data);
  const [action, setAction] = useState<{ attempt: Attempt; action: ProctorAction } | null>(null);
  const [timeline, setTimeline] = useState<Attempt | null>(null);
  const sorted = [...attempts].sort((a, b) =>
    (a.student_name ?? "").localeCompare(b.student_name ?? "", "id"),
  );
  const count = (status: Attempt["status"]) => attempts.filter((attempt) => attempt.status === status).length;
  return (
    <div className="flex flex-col gap-4">
      <div className="grid grid-cols-3 gap-2 sm:gap-3">
        <Stat label={t("quiz.attempt_status_in_progress")} value={count("in_progress")} />
        <Stat
          label={t("quiz.attempt_status_locked")}
          value={count("locked")}
          tone={count("locked") > 0 ? "danger" : undefined}
        />
        <Stat label={t("quiz.attempt_status_submitted")} value={count("submitted")} tone="ok" />
      </div>
      <Card className="flex flex-col gap-2 p-5">
        <CardTitle
          icon="eye"
          action={
            <Badge tone={connected ? "ok" : "neutral"}>
              {connected ? t("quiz.live") : t("quiz.reconnecting")}
            </Badge>
          }
        >
          {t("quiz.monitor_title")}
        </CardTitle>
        {sorted.length === 0 ? (
          <p className="text-base text-muted">{t("quiz.no_attempts_yet")}</p>
        ) : (
          <ul className="flex flex-col divide-y divide-line">
            {sorted.map((attempt) => (
              <AttemptRow
                key={attempt.id}
                attempt={attempt}
                onAction={(next) => setAction({ attempt, action: next })}
                onTimeline={() => setTimeline(attempt)}
              />
            ))}
          </ul>
        )}
      </Card>
      {action && (
        <ProctorDialog
          quizId={quiz.id}
          attempt={action.attempt}
          action={action.action}
          onClose={() => setAction(null)}
        />
      )}
      {timeline && <TimelineDialog attempt={timeline} onClose={() => setTimeline(null)} />}
    </div>
  );
}

function EssayCard({ quizId, answer }: { quizId: string; answer: EssayAnswer }) {
  const score = useScoreEssay(quizId);
  const [value, setValue] = useState("");
  return (
    <Card className="flex flex-col gap-3 p-5">
      <div className="flex flex-wrap items-baseline justify-between gap-2">
        <p className="font-bold">{answer.student_name}</p>
        <span className="text-sm text-muted">{t("quiz.max_points", { max: answer.max_points })}</span>
      </div>
      <p className="text-sm font-semibold text-soft whitespace-pre-line">{answer.question}</p>
      <p className="rounded-xl bg-subtle p-4 text-base leading-relaxed whitespace-pre-line">
        {answer.essay_text}
      </p>
      <form
        className="flex items-end gap-2"
        onSubmit={(event) => {
          event.preventDefault();
          score.mutate({ answerId: answer.answer_id, score: numberOrUndefined(value) ?? Number.NaN });
        }}
      >
        <TextField
          label={t("quiz.essay_score")}
          inputMode="decimal"
          value={value}
          onChange={(event) => setValue(event.target.value)}
          wrapperClassName="w-40"
        />
        <Button type="submit" variant="primary" disabled={score.isPending}>
          {t("ui.save")}
        </Button>
      </form>
      {score.isError && <Alert tone="danger">{errorMessage(score.error)}</Alert>}
    </Card>
  );
}

function Essays({ quiz }: { quiz: Quiz }) {
  const essays = useEssays(quiz.id);
  return (
    <QueryView query={essays}>
      {(items) =>
        items.length === 0 ? (
          <EmptyState icon="check" title={t("quiz.no_essays")} />
        ) : (
          <div className="flex flex-col gap-4">
            {items.map((answer) => (
              <EssayCard key={answer.answer_id} quizId={quiz.id} answer={answer} />
            ))}
          </div>
        )
      }
    </QueryView>
  );
}

function Analysis({ quiz }: { quiz: Quiz }) {
  const analysis = useQuizAnalysis(quiz.id);
  return (
    <QueryView query={analysis}>
      {(items) =>
        items.length === 0 ? (
          <EmptyState icon="chart" title={t("quiz.no_analysis")} />
        ) : (
          <div className="flex flex-col gap-4">
            <p className="text-sm text-muted">{t("quiz.analysis_intro")}</p>
            {items.map((stat, index) => (
              <Card key={stat.question_id} className="flex flex-col gap-3 p-5">
                <p className="text-base leading-relaxed whitespace-pre-line">
                  <span className="mr-2 font-extrabold text-brand-text">{index + 1}.</span>
                  {stat.body}
                </p>
                <div className="flex flex-wrap gap-2 text-sm">
                  <Badge tone="neutral">{t("quiz.responses", { count: stat.responses })}</Badge>
                  {stat.correct_percent !== null && (
                    <Badge tone="info">
                      {t("quiz.correct_percent", { value: formatNumber(stat.correct_percent, 0) })}
                    </Badge>
                  )}
                  <Badge tone="neutral">
                    {t("quiz.average_points", {
                      value: formatNumber(stat.average_points, 1),
                      max: stat.max_points,
                    })}
                  </Badge>
                  {stat.discrimination !== null && (
                    <Badge tone={stat.discrimination < 0.2 ? "warn" : "ok"}>
                      {t("quiz.discrimination", { value: formatNumber(stat.discrimination, 2) })}
                    </Badge>
                  )}
                </div>
                {stat.options.length > 0 && (
                  <ul className="flex flex-col gap-1.5">
                    {stat.options.map((option) => {
                      const share = stat.responses > 0 ? (option.count / stat.responses) * 100 : 0;
                      return (
                        <li key={option.option_id} className="flex flex-col gap-1">
                          <div className="flex justify-between gap-2 text-sm">
                            <span className={cn(option.correct && "font-bold text-ok")}>
                              {option.correct ? "✓ " : ""}
                              {option.body}
                            </span>
                            <span className="tabular-nums text-muted">{option.count}</span>
                          </div>
                          <div className="h-2 overflow-hidden rounded-full bg-line" aria-hidden="true">
                            <div
                              className={cn(
                                "h-full rounded-full",
                                option.correct ? "bg-ok" : "bg-line-strong",
                              )}
                              style={{ width: `${share}%` }}
                            />
                          </div>
                        </li>
                      );
                    })}
                  </ul>
                )}
              </Card>
            ))}
          </div>
        )
      }
    </QueryView>
  );
}

export function QuizTeacherView({ quiz }: { quiz: Quiz }) {
  const navigate = useNavigate();
  const remove = useDeleteQuiz(quiz.classroom_id);
  const [section, setSection] = useState<Section>("monitor");
  const [confirming, setConfirming] = useState(false);
  const sections: { id: Section; label: string }[] = [
    { id: "monitor", label: t("quiz.monitor_title") },
    { id: "essays", label: t("quiz.essays_title") },
    { id: "analysis", label: t("quiz.analysis_title") },
  ];
  return (
    <div className="flex flex-col gap-6">
      <Card className="flex flex-col gap-3 p-5">
        <div className="flex flex-wrap items-center gap-3">
          <QuizPhaseBadge quiz={quiz} />
          <span className="text-base text-muted">
            {t("quiz.attempt_count", { count: quiz.attempt_count ?? 0 })}
          </span>
        </div>
        <div className="grid grid-cols-2 gap-2.5 sm:flex sm:justify-end">
          <ButtonLink to={`/quizzes/${quiz.id}/edit`} icon="edit">
            {t("ui.edit")}
          </ButtonLink>
          <Button variant="danger" icon="trash" onClick={() => setConfirming(true)}>
            {t("ui.delete")}
          </Button>
        </div>
        {remove.isError && (
          <Alert tone="danger" className="w-full">
            {errorMessage(remove.error)}
          </Alert>
        )}
      </Card>
      <Segmented items={sections} value={section} onChange={setSection} label={t("quiz.teacher_sections")} />
      <div role="tabpanel">
        {section === "monitor" && <Monitor quiz={quiz} />}
        {section === "essays" && <Essays quiz={quiz} />}
        {section === "analysis" && <Analysis quiz={quiz} />}
      </div>
      <ConfirmDialog
        open={confirming}
        title={t("quiz.delete_title")}
        message={t("quiz.delete_confirm")}
        confirmLabel={t("ui.delete")}
        danger
        pending={remove.isPending}
        error={remove.error}
        onConfirm={() =>
          remove.mutate(quiz.id, {
            onSuccess: () => void navigate(`/classrooms/${quiz.classroom_id}/quizzes`, { replace: true }),
          })
        }
        onClose={() => setConfirming(false)}
      />
    </div>
  );
}
