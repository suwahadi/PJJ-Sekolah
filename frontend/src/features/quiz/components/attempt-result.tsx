import type { AttemptView } from "../../../shared/api/types";
import { cn } from "../../../shared/lib/cn";
import { formatDateTime, formatNumber } from "../../../shared/lib/format";
import { t } from "../../../shared/lib/i18n";
import { ButtonLink } from "../../../shared/ui/button";
import { Icon } from "../../../shared/ui/icon";
import { Alert, Badge, Card } from "../../../shared/ui/surface";
import { QuestionMedia, optionKey } from "./question-view";

function Review({ view }: { view: AttemptView }) {
  const items = [...view.items].sort((a, b) => a.position - b.position);
  if (!items.some((item) => item.review)) {
    return null;
  }
  return (
    <section className="flex flex-col gap-4">
      <h2 className="text-xl font-extrabold">{t("quiz.review_title")}</h2>
      {items.map((item, index) => {
        const chosen = item.answer?.option_id ?? null;
        const correct = item.review?.correct_option_id ?? null;
        return (
          <Card key={item.id} className="flex flex-col gap-4 p-5">
            <div className="flex flex-wrap items-center justify-between gap-2">
              <span className="text-sm font-semibold text-muted">
                {t("quiz.question_number", { number: index + 1 })}
              </span>
              {item.answer?.score !== undefined && item.answer.score !== null && (
                <Badge tone={item.answer.score > 0 ? "ok" : "danger"}>
                  {t("quiz.points", { score: formatNumber(item.answer.score, 1), max: item.max_points })}
                </Badge>
              )}
            </div>
            <p className="text-[17px] leading-relaxed font-semibold whitespace-pre-line">{item.body}</p>
            <QuestionMedia fileId={item.media_file_id} alt={t("quiz.question_image")} />
            {item.type === "mcq" ? (
              <ul className="flex flex-col gap-2">
                {item.options.map((option, optionIndex) => {
                  const isCorrect = option.id === correct;
                  const isChosen = option.id === chosen;
                  return (
                    <li
                      key={option.id}
                      className={cn(
                        "flex items-center gap-3 rounded-xl border px-4 py-3",
                        isCorrect
                          ? "border-ok bg-ok-bg"
                          : isChosen
                            ? "border-danger bg-danger-bg"
                            : "border-line bg-white",
                      )}
                    >
                      <span className="font-extrabold">{optionKey(optionIndex)}</span>
                      <span className="flex-1 whitespace-pre-line">{option.body}</span>
                      {isCorrect && <Icon name="check" className="text-ok" />}
                      {isChosen && !isCorrect && <Icon name="x" className="text-danger" />}
                    </li>
                  );
                })}
              </ul>
            ) : (
              <p className="rounded-xl bg-subtle px-4 py-3 whitespace-pre-line">
                {item.answer?.essay_text || t("quiz.no_answer")}
              </p>
            )}
            {item.review?.explanation && (
              <Alert tone="info">
                <span className="font-semibold">{t("quiz.explanation")}</span> {item.review.explanation}
              </Alert>
            )}
          </Card>
        );
      })}
    </section>
  );
}

export function AttemptResult({ view }: { view: AttemptView }) {
  const attempt = view.attempt;
  return (
    <main className="mx-auto flex w-full max-w-3xl flex-1 flex-col gap-6 px-4 py-8 md:px-8">
      <Card className="flex flex-col items-center gap-3 p-6 text-center md:p-8">
        <span className="grid size-14 place-items-center rounded-2xl bg-ok-bg text-ok">
          <Icon name="check" className="size-7" strokeWidth={2.6} />
        </span>
        <h1 className="text-2xl font-extrabold">{t("quiz.submitted_title")}</h1>
        {attempt.submitted_at && (
          <p className="text-[15px] text-muted">
            {t(attempt.submit_reason === "timeout" ? "quiz.submitted_timeout" : "quiz.submitted_at", {
              time: formatDateTime(attempt.submitted_at),
            })}
          </p>
        )}
        {attempt.score !== null && (
          <p className="mt-2 text-5xl font-extrabold tracking-tight text-brand-text">
            {formatNumber(attempt.score, 1)}
          </p>
        )}
        {attempt.needs_review && <Badge tone="info">{t("quiz.needs_review")}</Badge>}
        <ButtonLink to={`/quizzes/${attempt.quiz_id}`} variant="primary" className="mt-3">
          {t("quiz.back_to_quiz")}
        </ButtonLink>
      </Card>
      <Review view={view} />
    </main>
  );
}
