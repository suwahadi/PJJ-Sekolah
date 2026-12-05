import { useQueryClient } from "@tanstack/react-query";
import { useCallback, useRef, useState } from "react";
import { useParams } from "react-router";

import type { AttemptView, ExamEventResult } from "../../../shared/api/types";
import { usePublicSettings } from "../../../shared/hooks/use-branding";
import { useOnline } from "../../../shared/hooks/use-online";
import { cn } from "../../../shared/lib/cn";
import { formatTime } from "../../../shared/lib/format";
import { t } from "../../../shared/lib/i18n";
import { Button, ButtonLink } from "../../../shared/ui/button";
import { ErrorState, Loading } from "../../../shared/ui/feedback";
import { Icon } from "../../../shared/ui/icon";
import { ConfirmDialog } from "../../../shared/ui/layout";
import { Alert, Card } from "../../../shared/ui/surface";
import { quizKeys, useAttempt, useSubmitAttempt } from "../api/quizzes";
import { AttemptResult } from "../components/attempt-result";
import { QuestionNav } from "../components/question-nav";
import { QuestionView } from "../components/question-view";
import { Watermark } from "../components/watermark";
import { isAnswered, useAttemptAnswers } from "../hooks/use-attempt-answers";
import { formatClock, useCountdown } from "../hooks/use-countdown";
import { useExamGuard } from "../hooks/use-exam-guard";

const LOW_TIME_MS = 5 * 60_000;

function ExamFrame({ view, children }: { view: AttemptView; children: React.ReactNode }) {
  const settings = usePublicSettings();
  const school = settings.data?.["school.name"] || settings.data?.["branding.app_name"] || t("app.name");
  return (
    <div className="flex min-h-dvh flex-col">
      <header className="flex flex-wrap items-center justify-between gap-3 bg-brand px-4 pt-[max(12px,env(safe-area-inset-top))] pb-3 text-brand-on md:px-8">
        <div className="flex min-w-0 items-center gap-3">
          <span className="hidden size-10 shrink-0 place-items-center rounded-xl bg-accent text-[#12403c] sm:grid">
            <Icon name="school" />
          </span>
          <div className="min-w-0">
            <p className="truncate text-[13px] font-semibold opacity-75">{school}</p>
            <p className="truncate text-[17px] font-extrabold">{view.quiz_title}</p>
          </div>
        </div>
      </header>
      {children}
    </div>
  );
}

const LAST_MINUTE_MS = 60_000;

function Timer({ remaining }: { remaining: number }) {
  const low = remaining <= LOW_TIME_MS;
  const notice =
    remaining <= 0 ? "" : remaining <= LAST_MINUTE_MS ? t("quiz.last_minute") : low ? t("quiz.low_time") : "";
  return (
    <div
      role="timer"
      className={cn("rounded-xl px-3 py-1.5 text-right", low ? "bg-accent text-[#12403c]" : "bg-white/12")}
    >
      <div className="text-[13px] font-semibold opacity-80">{t("quiz.time_left")}</div>
      <div className="text-[22px] leading-tight font-extrabold tabular-nums">{formatClock(remaining)}</div>
      <span aria-live="polite" className="sr-only">
        {notice}
      </span>
    </div>
  );
}

function SaveStatus({ state, savedAt, pending }: { state: string; savedAt: number | null; pending: number }) {
  if (pending > 0) {
    return (
      <span className="flex items-center gap-1.5 text-sm font-semibold text-accent">
        <Icon name="offline" className="size-4" />
        {t("exam.pending_answers", { count: pending })}
      </span>
    );
  }
  if (state === "saving") {
    return <span className="text-sm opacity-80">{t("quiz.saving")}</span>;
  }
  if (savedAt) {
    return (
      <span className="flex items-center gap-1.5 text-sm opacity-90">
        <Icon name="check" className="size-4 text-[#7fd3a8]" />
        {t("quiz.saved_at", { time: formatTime(new Date(savedAt)) })}
      </span>
    );
  }
  return null;
}

function ActiveAttempt({ view }: { view: AttemptView }) {
  const client = useQueryClient();
  const online = useOnline();
  const attempt = view.attempt;
  const items = [...view.items].sort((a, b) => a.position - b.position);
  const refresh = useCallback(() => {
    void client.invalidateQueries({ queryKey: quizKeys.attempt(attempt.id) });
  }, [client, attempt.id]);
  const { answers, update, saveState, savedAt, pending, rejected, dismissRejected, settle } =
    useAttemptAnswers(attempt.id, items, refresh);
  const submit = useSubmitAttempt(attempt.id);
  const submitKey = useRef(crypto.randomUUID());
  const [current, setCurrent] = useState(0);
  const [flagged, setFlagged] = useState<Set<string>>(new Set());
  const [confirming, setConfirming] = useState(false);
  const [blocked, setBlocked] = useState(false);
  const [strikes, setStrikes] = useState<ExamEventResult | null>(null);
  const [started, setStarted] = useState(!view.anti_cheat.require_fullscreen);

  const guard = useExamGuard({
    attemptId: attempt.id,
    enabled: true,
    requireFullscreen: view.anti_cheat.require_fullscreen,
    blockCopy: view.anti_cheat.block_copy,
    detectDevtools: view.anti_cheat.count_devtools,
    onReport: (result) => {
      if (result.counted) {
        setStrikes(result);
      }
      if (result.status !== "in_progress") {
        refresh();
      }
    },
  });

  const finish = useCallback(async () => {
    const left = await settle();
    if (left > 0) {
      setBlocked(true);
      return;
    }
    submit.mutate(submitKey.current);
  }, [settle, submit]);

  const autoSubmit = useCallback(() => {
    if (!submit.isPending && !submit.isSuccess) {
      void finish();
    }
  }, [finish, submit.isPending, submit.isSuccess]);
  const remaining = useCountdown(attempt.deadline_at, true, autoSubmit);

  const item = items[current];
  const answeredCount = items.filter((entry) => isAnswered(answers[entry.id])).length;
  const unanswered = items.length - answeredCount;
  const toggleFlag = (id: string) =>
    setFlagged((set) => {
      const next = new Set(set);
      if (next.has(id)) {
        next.delete(id);
      } else {
        next.add(id);
      }
      return next;
    });

  if (guard.otherTabActive) {
    return (
      <main className="mx-auto flex w-full max-w-lg flex-1 flex-col justify-center p-6">
        <Alert tone="danger">{t("exam.other_tab")}</Alert>
      </main>
    );
  }

  if (!started) {
    return (
      <main className="mx-auto flex w-full max-w-lg flex-1 flex-col justify-center gap-4 p-6">
        <Card className="flex flex-col gap-4 p-6">
          <h1 className="text-xl font-extrabold">{t("quiz.fullscreen_title")}</h1>
          <p className="text-base leading-relaxed text-soft">
            {guard.fullscreenSupported ? t("quiz.fullscreen_body") : t("quiz.fullscreen_unsupported")}
          </p>
          <Button
            variant="primary"
            onClick={() => {
              void guard.requestFullscreen().finally(() => setStarted(true));
            }}
          >
            {t("quiz.begin")}
          </Button>
        </Card>
      </main>
    );
  }

  if (!item) {
    return null;
  }

  const disabled = submit.isPending;
  const nav = (layout: "grid" | "strip") => (
    <QuestionNav
      items={items}
      answers={answers}
      flagged={flagged}
      current={current}
      onGo={setCurrent}
      layout={layout}
      onSubmit={() => setConfirming(true)}
    />
  );

  return (
    <>
      {view.watermark && <Watermark name={view.watermark.name} identifier={view.watermark.identifier} />}
      <div className="sticky top-0 z-20 flex items-center justify-between gap-3 bg-brand px-4 pb-3 text-brand-on md:px-8">
        <SaveStatus state={saveState} savedAt={savedAt} pending={pending} />
        <Timer remaining={remaining} />
      </div>
      {rejected > 0 && (
        <div
          role="alert"
          className="flex items-center justify-between gap-3 bg-danger-bg px-4 py-2.5 text-sm font-semibold text-danger md:px-8"
        >
          <span>{t("exam.rejected_answers", { count: rejected })}</span>
          <button
            type="button"
            onClick={dismissRejected}
            aria-label={t("ui.close")}
            className="grid size-11 shrink-0 place-items-center"
          >
            <Icon name="x" className="size-4" />
          </button>
        </div>
      )}
      {!online && (
        <div role="status" className="bg-warn-bg px-4 py-2.5 text-sm font-semibold text-warn md:px-8">
          {t("exam.offline_saved")}
        </div>
      )}
      <div className="border-b border-line bg-surface lg:hidden">{nav("strip")}</div>
      <main className="mx-auto flex w-full max-w-[1180px] flex-1 flex-col gap-5 px-4 py-5 pb-32 md:px-8 lg:flex-row lg:items-start lg:gap-6 lg:py-8 lg:pb-10">
        <section className="flex min-w-0 flex-1 flex-col gap-5 rounded-2xl border border-line bg-surface p-5 md:p-7">
          {strikes && (
            <Alert tone="warn">
              {t("exam.violation_warning", { count: strikes.strikes, limit: strikes.violation_limit })}
            </Alert>
          )}
          <div className="flex flex-wrap items-center justify-between gap-2 text-[15px] font-semibold text-muted">
            <span>
              {t("quiz.question_of", { number: current + 1, total: items.length })} ·{" "}
              {t(item.type === "mcq" ? "quiz.type_mcq" : "quiz.type_essay")}
            </span>
            <button
              type="button"
              onClick={() => toggleFlag(item.id)}
              aria-pressed={flagged.has(item.id)}
              className="flex min-h-11 items-center gap-2 rounded-lg px-2 text-warn hover:bg-warn-bg"
            >
              <Icon name="flag" className="size-4" />
              {flagged.has(item.id) ? t("quiz.unflag") : t("quiz.flag")}
            </button>
          </div>
          <QuestionView
            item={item}
            answer={answers[item.id]}
            disabled={disabled}
            onChoose={(optionId) => update(item.id, { optionId })}
            onEssay={(essayText) => update(item.id, { essayText }, true)}
          />
          <div className="hidden justify-between gap-3 pt-2 lg:flex">
            <Button
              icon="left"
              onClick={() => setCurrent((index) => Math.max(0, index - 1))}
              disabled={current === 0}
            >
              {t("quiz.previous")}
            </Button>
            <Button
              variant="primary"
              onClick={() => setCurrent((index) => Math.min(items.length - 1, index + 1))}
              disabled={current === items.length - 1}
            >
              {t("quiz.next")}
              <Icon name="right" />
            </Button>
          </div>
        </section>
        <aside className="hidden w-80 shrink-0 flex-col gap-4 lg:flex">
          <Card className="flex flex-col gap-4 p-5">
            <h2 className="text-[17px] font-extrabold">{t("quiz.question_numbers")}</h2>
            {nav("grid")}
            <p className="text-[15px] text-soft">
              {t("quiz.answered_of", { count: answeredCount, total: items.length })}
            </p>
            <Button variant="accent" icon="check" onClick={() => setConfirming(true)} disabled={disabled}>
              {t("quiz.submit")}
            </Button>
          </Card>
          <p className="rounded-xl bg-brand-soft px-4 py-3 text-sm leading-relaxed text-soft">
            {t("quiz.stay_notice")}
          </p>
        </aside>
      </main>
      <div className="fixed inset-x-0 bottom-0 z-20 flex gap-2.5 border-t border-line bg-surface pt-3 pr-[max(16px,env(safe-area-inset-right))] pb-[max(12px,env(safe-area-inset-bottom))] pl-[max(16px,env(safe-area-inset-left))] lg:hidden">
        <Button
          aria-label={t("quiz.previous")}
          onClick={() => setCurrent((index) => Math.max(0, index - 1))}
          disabled={current === 0}
          className="w-13 px-0"
        >
          <Icon name="left" />
        </Button>
        {current === items.length - 1 ? (
          <Button
            variant="accent"
            icon="check"
            className="flex-1"
            onClick={() => setConfirming(true)}
            disabled={disabled}
          >
            {t("quiz.submit")}
          </Button>
        ) : (
          <Button variant="primary" className="flex-1" onClick={() => setCurrent((index) => index + 1)}>
            {t("quiz.next")}
          </Button>
        )}
      </div>
      <ConfirmDialog
        open={confirming}
        title={t("quiz.submit_title")}
        message={
          <div className="flex flex-col gap-3">
            <p>
              {unanswered > 0
                ? t("quiz.submit_unanswered", { count: unanswered })
                : t("quiz.submit_all_answered")}
            </p>
            <p>{t("quiz.submit_final")}</p>
            {blocked && <Alert tone="warn">{t("quiz.submit_blocked_offline")}</Alert>}
          </div>
        }
        confirmLabel={t("quiz.submit")}
        pending={submit.isPending}
        error={submit.error}
        onConfirm={() => void finish()}
        onClose={() => {
          setConfirming(false);
          setBlocked(false);
        }}
      />
    </>
  );
}

function LockedAttempt({ view }: { view: AttemptView }) {
  return (
    <main className="mx-auto flex w-full max-w-lg flex-1 flex-col justify-center gap-4 p-6">
      <Card className="flex flex-col items-center gap-4 p-6 text-center">
        <span className="grid size-14 place-items-center rounded-2xl bg-danger-bg text-danger">
          <Icon name="lock" className="size-7" />
        </span>
        <h1 className="text-xl font-extrabold">{t("exam.locked")}</h1>
        <p className="text-base text-soft">
          {t("quiz.locked_detail", { count: view.attempt.violation_count })}
        </p>
        <ButtonLink to={`/quizzes/${view.attempt.quiz_id}`}>{t("quiz.back_to_quiz")}</ButtonLink>
      </Card>
    </main>
  );
}

export default function AttemptPage() {
  const { attemptId = "" } = useParams();
  const attempt = useAttempt(attemptId);
  if (attempt.isPending) {
    return (
      <div className="grid min-h-dvh place-items-center">
        <Loading />
      </div>
    );
  }
  if (attempt.isError || !attempt.data) {
    return (
      <div className="mx-auto max-w-lg p-6">
        <ErrorState error={attempt.error} onRetry={() => void attempt.refetch()} />
      </div>
    );
  }
  const view = attempt.data;
  const status = view.attempt.status;
  return (
    <ExamFrame view={view}>
      {status === "in_progress" && <ActiveAttempt key={view.attempt.id} view={view} />}
      {status === "locked" && <LockedAttempt view={view} />}
      {(status === "submitted" || status === "void") && <AttemptResult view={view} />}
    </ExamFrame>
  );
}
